package verification_test

import (
	"context"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	code "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func protectedEvidenceCall(t *testing.T, call api.AgentCall, denyAt int, configured ...broker.EvidenceProviders) (api.WorkflowReply, error) {
	t.Helper()
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	if denyAt < 0 {
		t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	op, fp, err := gateway.BindCatalogCall(call)
	if err != nil {
		t.Fatal(err)
	}
	a := agentAttempt("setup", op)
	a.Operation = op
	a.RequestFingerprint = &fp
	p := storedPolicy(a, true)
	p.RequiredTool = op
	g, host, _, _ := ownerFor(t, a, &bc.ProjectRecordsResult{Policy: &p}, true)
	checks := 0
	fence := scopedFence(func(ctx context.Context, _ api.AgentAttempt, use func(context.Context, bc.StoredAttemptPolicy) error) (bool, error) {
		checks++
		current := p
		if checks == denyAt {
			current.StepPermits = false
		}
		return true, use(ctx, current)
	})
	e := broker.CatalogEndpoint{Enabled: true, Profile: a.ProfileId, Records: g.Records, Policy: fence, ToolAvailable: func(context.Context, string) (bool, error) { return true, nil }}
	providers := broker.EvidenceProviders{Scope: bc.EvidenceScope{ProjectId: a.Caller.ProjectId, SnapshotId: "r1"}, Observe: observeReviewFixture}
	if len(configured) > 0 {
		providers = configured[0]
	}
	dispatch, err := e.EvidenceDispatcher(providers)
	if err != nil {
		return nil, err
	}
	var got api.WorkflowReply
	admitted := api.AgentDispatch{Attempt: a, Request: call}

	err = dispatch(ctx, host, admitted, func(_ context.Context, r api.WorkflowReply) error {
		if got != nil {
			t.Fatal("duplicate publication")
		}
		got = r
		return nil
	})
	return got, err
}

func observeReviewFixture(_ context.Context, c bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
	r := bc.RepositoryEvidenceResult{Scope: c.Scope, Exchange: c.Exchange, GraphGeneration: new("generation")}
	switch c.UseCaseId {
	case "UC11":
		r.Change = &bc.ChangeEvidence{StateId: "r1", Paths: []bc.PathTestEvidence{{Path: "main.go", RunLinks: []bc.TestLink{{TestId: "MainTest", Basis: "entry"}}}}}
	case "UC13":
		r.EditTargets = []bc.EditEvidence{{EditRole: "entry", QualifiedName: "App::Main", Location: "main.go:3", Relevance: "entry"}}
	case "UC12":
		r.Dependencies = &bc.RepositoryEvidence{Elements: []string{"Main"}}
	case "UC14":
		r.Examination = &bc.Examination{SnapshotId: "r1", Scope: "app", Accessible: false}
	}
	return r, nil
}
func TestMilestone5ProtectedEvidence(t *testing.T) {
	snapshot := api.SnapshotSelection{SnapshotKey: "r1"}
	calls := []api.AgentCall{
		api.SelectTests{Repository: snapshot, ChangedPaths: []string{"main.go"}},
		api.LocateEditTargets{Repository: snapshot, Intent: code.EditIntent{RequiredRoles: []string{"entry"}}},
		api.AssessChangeImpact{Repository: snapshot, Targets: []string{"Main"}},
		api.ExamineCodebase{Repository: snapshot, Scope: new("app")},
	}
	for _, call := range calls {
		t.Run(call.ModelType(), func(t *testing.T) {
			for _, deny := range []int{-1, 1, 2, 0} {
				got, err := protectedEvidenceCall(t, call, deny)
				if deny != 0 {
					if got != nil || err == nil {
						t.Fatalf("unprotected reply %+v %v", got, err)
					}
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				switch r := got.(type) {
				case api.TestSelectionReply:
					if len(r.TestsToRun) != 1 || r.TestsToRun[0].TestId != "MainTest" || len(r.TestsToUpdate) != 0 {
						t.Fatal(r)
					}
				case api.EditLocationReply:
					if !r.Complete || len(r.Targets) != 1 || r.Targets[0].QualifiedName != "App::Main" {
						t.Fatal(r)
					}
				case api.ChangeImpactReply:
					if len(r.Direct) != 1 || r.Direct[0] != "Main" {
						t.Fatal(r)
					}
				case api.ExaminationReply:
					if r.ExaminationId != nil {
						t.Fatal("released inaccessible examination")
					}
				default:
					t.Fatalf("no typed result %T", got)
				}
			}
		})
	}
}

func TestMilestone5ExaminationAcrossCalls(t *testing.T) {
	adapter := setupAdapter(t, "package Origin;")
	if err := os.WriteFile(filepath.Join(adapter.SnapshotRoot, "model/SubmittedDraft.sysml"), []byte("package ModelBase { part def Component; }"), 0600); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(t.TempDir(), "evidence.db")
	p := broker.EvidenceProviders{Scope: adapter.Scope, Entry: "model/entry.sysml", Model: adapter.Run,
		Records: func(ctx context.Context, port bc.ProjectRecordsPort) error { return records.Run(ctx, db, port) },
		Observe: func(ctx context.Context, c bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
			return bc.RepositoryEvidenceResult{Scope: c.Scope, Exchange: c.Exchange, GraphGeneration: new("g"), Examination: &bc.Examination{
				SnapshotId: "pinned", Scope: "app", Accessible: true, ClearScope: true, CitedEvidence: []string{"pinned:app/main.go:1 declares main"},
			}}, nil
		}}
	got, err := protectedEvidenceCall(t, api.ExamineCodebase{Repository: api.SnapshotSelection{SnapshotKey: "pinned"}, Scope: new("app")}, 0, p)
	if err != nil {
		t.Fatal(err)
	}
	exam := got.(api.ExaminationReply)
	if exam.ExaminationId == nil || len(exam.CitedEvidence) != 1 {
		t.Fatal(exam)
	}
	q := api.ValidateDrafts{ExaminationId: *exam.ExaminationId, Drafts: []string{"package App { part p : Missing; }", "package App { part p : ModelBase::Component; }", "package App { part p : ModelBase::Component; }"}}
	got, err = protectedEvidenceCall(t, q, 0, p)
	if err != nil {
		t.Fatal(err)
	}
	r := got.(api.DraftValidationReply)
	if len(r.Receipts) != 3 {
		t.Fatal(r)
	}
	for i, want := range []string{"failed", "passed", "passed"} {
		if r.Receipts[i].Status != want || r.Receipts[i].Contents != q.Drafts[i] {
			t.Fatal(r)
		}
	}
	p.Model = nil
	got, err = protectedEvidenceCall(t, q, 0, p)
	if err != nil {
		t.Fatal(err)
	}
	r = got.(api.DraftValidationReply)
	if len(r.Receipts) != len(q.Drafts) {
		t.Fatal(r)
	}
	for i, receipt := range r.Receipts {
		if receipt.Contents != q.Drafts[i] || receipt.Status != "incomplete" || receipt.Blocker == nil {
			t.Fatal(receipt)
		}
	}
	q.ExaminationId = "unknown"
	got, err = protectedEvidenceCall(t, q, 0, p)
	if err != nil {
		t.Fatal(err)
	}
	r = got.(api.DraftValidationReply)
	if len(r.Receipts) != 0 || len(r.Clarification) == 0 {
		t.Fatal(r)
	}
}
func TestMilestone5UnavailableRevision(t *testing.T) {
	p := broker.EvidenceProviders{Scope: bc.EvidenceScope{ProjectId: "project-1", SnapshotId: "v2"}, Observe: func(context.Context, bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
		t.Error("read alternate revision")
		return bc.RepositoryEvidenceResult{}, nil
	}}
	got, err := protectedEvidenceCall(t, api.ExamineCodebase{Repository: api.SnapshotSelection{SnapshotKey: "v1"}, Scope: new("app")}, 0, p)
	if err != nil {
		t.Fatal(err)
	}
	r := got.(api.ExaminationReply)
	if r.ExaminationId != nil || len(r.CitedEvidence) > 0 || len(r.Clarification) == 0 || r.SnapshotId == nil || *r.SnapshotId != "v1" {
		t.Fatal(r)
	}
}

func TestMilestone5NamedScopeRevisions(t *testing.T) {
	db := filepath.Join(t.TempDir(), "records.db")
	for _, revision := range []string{"v1", "v2"} {
		root := filepath.Join(t.TempDir(), "src", "app")
		if err := os.MkdirAll(root, 0700); err != nil {
			t.Fatal(err)
		}
		var want []string
		files := []string{"api.go", "api_test.go"}
		for i, file := range files {
			line := []string{"func API_" + revision + "() {}", "func TestAPI_" + revision + "(t *testing.T) {}"}[i]
			if err := os.WriteFile(filepath.Join(root, file), []byte(line), 0600); err != nil {
				t.Fatal(err)
			}
			want = append(want, revision+":src/app/"+file+":1 "+line)
		}
		p := broker.EvidenceProviders{Scope: bc.EvidenceScope{ProjectId: "project-1", SnapshotId: revision},
			Records: func(ctx context.Context, port bc.ProjectRecordsPort) error { return records.Run(ctx, db, port) },
			Observe: func(ctx context.Context, c bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
				exam := bc.Examination{SnapshotId: c.Scope.SnapshotId, Scope: "App::API", Accessible: true, ClearScope: true}
				for _, file := range files {
					line, err := os.ReadFile(filepath.Join(root, file))
					if err != nil {
						return bc.RepositoryEvidenceResult{}, err
					}
					exam.CitedEvidence = append(exam.CitedEvidence, c.Scope.SnapshotId+":src/app/"+file+":1 "+string(line))
				}
				return bc.RepositoryEvidenceResult{Scope: c.Scope, Exchange: c.Exchange, GraphGeneration: new("g"), Examination: &exam}, nil
			}}
		got, err := protectedEvidenceCall(t, api.ExamineCodebase{Repository: api.SnapshotSelection{SnapshotKey: revision}, Scope: new("App::API")}, 0, p)
		if err != nil {
			t.Fatal(err)
		}
		r := got.(api.ExaminationReply)
		if r.ExaminationId == nil || !slices.Equal(r.CitedEvidence, want) {
			t.Errorf("%s: %+v", revision, r)
		}
	}
}
