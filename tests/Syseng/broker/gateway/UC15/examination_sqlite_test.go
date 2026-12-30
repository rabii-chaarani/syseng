package verification_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Reopen the actual policy and examination database for each client call.
func liveExamination(t *testing.T, path string, p broker.EvidenceProviders, call api.AgentCall, who string, fault string) (api.WorkflowReply, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	op, fp, err := gateway.BindCatalogCall(call)
	if err != nil {
		t.Fatal(err)
	}
	a := agentAttempt(rand.Text(), op)
	a.Caller.PrincipalId = who
	a.Operation, a.RequestFingerprint = op, &fp
	store, err := records.OpenPolicyStore(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	cfg := records.CurrentAttemptPolicyConfig{Caller: a.Caller, Operation: op, PolicyRevision: "p1", Workflow: "Codebase", Step: "Model", RequiredTool: op, RequiredStep: "Model", StepPermits: true}
	if err := store.InitializeCurrentPolicies(ctx, []records.CurrentAttemptPolicyConfig{cfg}); err != nil {
		t.Fatal(err)
	}
	ports := broker.NewConnections()
	ready, done := make(chan struct{}), make(chan error, 1)
	go func() { done <- store.RunWithReadiness(ctx, ports.SysengBrokerProjectRecordsAccess, ready) }()
	select {
	case <-ready:
	case err := <-done:
		t.Fatal(err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	defer func() { cancel(); <-done }()
	if fault == "write" {
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		if _, err := db.Exec("CREATE TRIGGER stop_examination BEFORE INSERT ON project_records BEGIN SELECT RAISE(ABORT,'not stored'); END"); err != nil {
			t.Fatal(err)
		}
	}
	checks := 0
	endpoint := broker.CatalogEndpoint{Enabled: true, Profile: a.ProfileId, Records: ports.SysengBrokerGatewayRecords, Policy: store, ToolAvailable: func(_ context.Context, k string) (bool, error) {
		checks++
		if fault == "cancel" && checks == 3 {
			cancel()
		}
		return k == op && !(fault == "deny" && checks == 3), nil
	}}
	p.Records = func(ctx context.Context, port bc.ProjectRecordsPort) error { return records.Run(ctx, path, port) }
	dispatch, err := endpoint.EvidenceDispatcher(p)
	if err != nil {
		t.Fatal(err)
	}
	host, _ := hostForAttempt(a)
	var got api.WorkflowReply
	err = dispatch(ctx, host, api.AgentDispatch{Attempt: a, Request: call}, func(_ context.Context, r api.WorkflowReply) error { got = r; return nil })
	return got, err
}

func TestUC14LiveExaminationAcrossRestart(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	model := setupAdapter(t, "package Origin { part def Component; }")
	path := filepath.Join(t.TempDir(), "project.sqlite")
	p := broker.EvidenceProviders{Scope: model.Scope, Entry: "model/entry.sysml", Model: model.Run, Observe: func(_ context.Context, c bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
		return bc.RepositoryEvidenceResult{Scope: c.Scope, Exchange: c.Exchange, GraphGeneration: new("g1"), Examination: &bc.Examination{Accessible: true, ClearScope: true, Scope: " app ", SnapshotId: c.Scope.SnapshotId, CitedEvidence: []string{"pinned:app/main.go:1 declares main"}}}, nil
	}}
	req := api.ExamineCodebase{Repository: api.SnapshotSelection{SnapshotKey: model.Scope.SnapshotId}, Scope: new("app")}
	for _, fault := range []string{"deny", "cancel", "write"} {
		dbPath := filepath.Join(t.TempDir(), "project.sqlite")
		reply, err := liveExamination(t, dbPath, p, req, "owner", fault)
		if err == nil || reply != nil {
			t.Fatalf("%s published an examination", fault)
		}
		db, err := sql.Open("sqlite", "file:"+dbPath+"?mode=ro")
		if err != nil {
			t.Fatal(err)
		}
		var count int
		err = db.QueryRow("SELECT count(*) FROM project_records WHERE record_type='examination'").Scan(&count)
		db.Close()
		expected := 1
		if fault == "write" {
			expected = 0
		}
		if err != nil || count != expected {
			t.Fatalf("%s retained %d examinations: %v", fault, count, err)
		}
	}
	got, err := liveExamination(t, path, p, req, "owner", "")
	exam, ok := got.(api.ExaminationReply)
	if err != nil || !ok || exam.ExaminationId == nil || len(exam.CitedEvidence) != 1 {
		t.Fatalf("same database examination failed: %v, %+v", err, got)
	}
	draft := api.ValidateDrafts{ExaminationId: *exam.ExaminationId, Drafts: []string{"package Draft { part p : Missing; }", "package Draft { part p : Origin::Component; }", "package Draft { part p : Origin::Component; }"}}
	missing := draft
	missing.ExaminationId = "missing"
	result, err := liveExamination(t, path, p, missing, "owner", "")
	blocked, ok := result.(api.DraftValidationReply)
	if err != nil || !ok || len(blocked.Receipts) != 0 || len(blocked.Clarification) == 0 {
		t.Fatal("unknown examination was actionable")
	}
	for _, test := range []struct{ who, snapshot string }{{"other", "pinned"}, {"owner", "other"}, {"owner", "pinned"}} {
		current := p
		current.Scope.SnapshotId = test.snapshot
		reply, err := liveExamination(t, path, current, draft, test.who, "")
		r, ok := reply.(api.DraftValidationReply)
		if err != nil || !ok {
			t.Fatalf("reopened submission: %v, %T", err, reply)
		}
		if test.who != "owner" || test.snapshot != "pinned" {
			if len(r.Receipts) != 0 || len(r.Clarification) == 0 {
				t.Fatal("unbound examination released results")
			}
			continue
		}
		if len(r.Receipts) != 3 {
			t.Fatal("lost examination after restart")
		}
		for i, want := range []string{"failed", "passed", "passed"} {
			if r.Receipts[i].Status != want || r.Receipts[i].Contents != draft.Drafts[i] {
				t.Fatalf("receipt %d = %+v", i, r.Receipts[i])
			}
		}
	}
}
