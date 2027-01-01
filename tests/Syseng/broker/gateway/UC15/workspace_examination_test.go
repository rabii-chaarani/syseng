package verification_test

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC14WorkspaceHandoff(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "project.sqlite")
	agent := agentAttempt("test", "syseng_examine_codebase").Caller
	who := api.AuthenticatedCaller{PrincipalId: "engineer", ProjectId: agent.ProjectId, Role: api.CallerRoleEngineer}
	g := new(gateway.OperationGateway)
	access := gateway.WorkspaceExamination{Author: agent, SnapshotID: "pinned", Enrolled: func(context.Context, api.AuthenticatedCaller) bool { return true }}
	var store *records.PolicyStore
	open := func() {
		s, err := records.OpenPolicyStore(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		access.Records, store = s, s
	}
	open()
	q := api.StartExamination{Repository: api.SnapshotSelection{SnapshotKey: "pinned"}, Scope: "app", Intent: []string{"Show dependencies", "Check retries"}}
	if _, err := g.StartExamination(ctx, access, who, q); err != nil {
		t.Fatal(err)
	}
	pending, err := g.StartExamination(ctx, access, who, q)
	if err != nil || pending.Outcome != api.UC01OutcomeQuestion || pending.ExaminationIntake == nil || pending.ExaminationIntake.Id == "" {
		t.Fatalf("pending: %+v %v", pending, err)
	}
	id := pending.ExaminationIntake.Id
	changed := q
	changed.Intent = []string{"replace"}
	if _, err := g.StartExamination(ctx, access, who, changed); err == nil {
		t.Fatal("overwrote intent")
	}
	changed = q
	changed.Repository.SnapshotKey = "other"
	if _, err := g.StartExamination(ctx, access, who, changed); err == nil {
		t.Fatal("unbound pin")
	}
	store.Close()
	p := broker.EvidenceProviders{Scope: bc.EvidenceScope{ProjectId: agent.ProjectId, SnapshotId: "pinned"}, Observe: func(_ context.Context, c bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
		return bc.RepositoryEvidenceResult{Scope: c.Scope, Exchange: c.Exchange, GraphGeneration: new("g1"), Examination: &bc.Examination{Accessible: true, ClearScope: true, Scope: c.Selection[0], SnapshotId: c.Scope.SnapshotId, CitedEvidence: []string{"pinned:app/main.go:1 declares main"}, Gaps: []string{"Missing tests"}}}, nil
	}}
	req := api.ExamineCodebase{Repository: q.Repository, Scope: &q.Scope}
	for _, tc := range []struct{ agent, scope, fault, enabled string }{
		{"other", "app", "", "1"},
		{agent.PrincipalId, "lib", "", "1"},
		{agent.PrincipalId, "app", "deny", "1"},
		{agent.PrincipalId, "app", "", "0"},
	} {
		t.Setenv("SYSENG_ENABLE_WORKSPACE", tc.enabled)
		call := req
		call.Scope = &tc.scope
		_, err := liveExamination(t, path, p, call, tc.agent, tc.fault)
		if (err != nil) != (tc.fault != "") {
			t.Fatal(tc, err)
		}
		t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
		open()
		status, err := g.ReadExamination(ctx, access, who, id)
		if err != nil || status.Outcome != api.UC01OutcomeQuestion || len(status.Citations) > 0 {
			t.Fatalf("linked unrelated call %+v: %+v %v", tc, status, err)
		}
		store.Close()
	}
	missing := p
	missing.Observe = func(_ context.Context, c bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
		return bc.RepositoryEvidenceResult{Scope: c.Scope, Exchange: c.Exchange, GraphGeneration: new("g1"), Gaps: []string{"Source unavailable"}}, nil
	}
	if _, err := liveExamination(t, path, missing, req, agent.PrincipalId, ""); err != nil {
		t.Fatal(err)
	}
	open()
	blocked, err := g.ReadExamination(ctx, access, who, id)
	if err != nil || blocked.Outcome != api.UC01OutcomeBlocked || len(blocked.Gaps) == 0 || len(blocked.Citations) > 0 {
		t.Fatalf("missing source: %+v %v", blocked, err)
	}
	store.Close()
	got, err := liveExamination(t, path, p, req, agent.PrincipalId, "")
	exam, ok := got.(api.ExaminationReply)
	if err != nil || !ok || exam.ExaminationId == nil {
		t.Fatalf("agent: %+v %v", got, err)
	}
	open()
	defer store.Close()
	status, err := g.ReadExamination(ctx, access, who, id)
	if err != nil || status.Outcome != api.UC01OutcomeAccepted || status.SourceRevision == nil || *status.SourceRevision != "pinned" ||
		status.ExaminationIntake == nil || status.ExaminationIntake.ExaminationId == nil || *status.ExaminationIntake.ExaminationId != *exam.ExaminationId ||
		!slices.Equal(status.ExaminationIntake.Intent, q.Intent) || !slices.Equal(status.Citations, exam.CitedEvidence) || len(status.Citations) != 1 ||
		!slices.Equal(status.Gaps, exam.Gaps) || len(status.Gaps) == 0 {
		t.Fatalf("resume: %+v %v", status, err)
	}
	other := who
	other.PrincipalId = "other"
	if _, err := g.ReadExamination(ctx, access, other, id); err == nil {
		t.Fatal("cross-engineer read")
	}
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "0")
	if _, err := g.ReadExamination(ctx, access, who, id); err == nil {
		t.Fatal("disabled read")
	}
}
