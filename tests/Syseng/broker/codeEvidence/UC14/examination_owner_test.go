package verification_test

import (
	"context"
	"slices"
	"testing"
	"time"

	codeevidence "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestMilestone5UC14CompleteExaminationPersistsExactScopedEvidence(t *testing.T) {
	dispatch, scope := milestone5UC14ExaminationDispatch("invocation-complete", "services/billing")
	generation := "graph-generation-42"
	examined := brokercontracts.Examination{
		SnapshotId: scope.SnapshotId,
		Scope:      "services/billing",
		Accessible: true,
		ClearScope: true,
		CitedEvidence: modelvalue.List[string]{
			"snapshot-42:services/billing/src/billing/handler.go:17-29 routes billing requests through the policy check",
			"snapshot-42:services/billing/tests/billing/handler_test.go:10-31 checks the policy rejection path",
		},
	}
	result := brokercontracts.RepositoryEvidenceResult{
		Scope: scope, GraphGeneration: &generation, Examination: &examined,
	}

	reply, call, retained := runMilestone5UC14Examination(t, dispatch, result, true)
	if call.UseCaseId != "UC14" || call.Scope != scope || !slices.Equal(call.Selection, modelvalue.List[string]{"services/billing"}) {
		t.Fatalf("repository examination request = %#v", call)
	}
	if reply.ExaminationId == nil || *reply.ExaminationId != dispatch.InvocationId || reply.SnapshotId == nil || *reply.SnapshotId != scope.SnapshotId || reply.Scope == nil || *reply.Scope != examined.Scope {
		t.Fatalf("examination reply binding = %#v", reply)
	}
	if !slices.Equal(reply.CitedEvidence, examined.CitedEvidence) || len(reply.Gaps) != 0 || len(reply.Clarification) != 0 {
		t.Fatalf("complete examination reply = %#v", reply)
	}
	wantRetained := brokercontracts.RetainedExamination{ExaminationId: dispatch.InvocationId, Caller: dispatch.Caller, Examined: examined}
	if retained == nil || retained.ExaminationId != wantRetained.ExaminationId || retained.Caller != wantRetained.Caller ||
		retained.Examined.SnapshotId != examined.SnapshotId || retained.Examined.Scope != examined.Scope ||
		retained.Examined.Accessible != examined.Accessible || retained.Examined.ClearScope != examined.ClearScope ||
		!slices.Equal(retained.Examined.CitedEvidence, examined.CitedEvidence) || !slices.Equal(retained.Examined.Gaps, examined.Gaps) {
		t.Fatalf("retained examination = %#v, want %#v", retained, wantRetained)
	}
}

func TestMilestone5UC14PartialExaminationKeepsSupportedCitationsAndGaps(t *testing.T) {
	dispatch, scope := milestone5UC14ExaminationDispatch("invocation-partial", "services/billing")
	generation := "graph-generation-42"
	examined := brokercontracts.Examination{
		SnapshotId: scope.SnapshotId,
		Scope:      "services/billing",
		Accessible: true,
		ClearScope: true,
		CitedEvidence: modelvalue.List[string]{
			"snapshot-42:services/billing/src/billing/handler.go:17-29 routes requests through the policy check",
		},
		Gaps: modelvalue.List[string]{"retry behavior depends on runtime configuration; provide the deployed configuration and an execution trace"},
	}

	reply, _, retained := runMilestone5UC14Examination(t, dispatch, brokercontracts.RepositoryEvidenceResult{
		Scope: scope, GraphGeneration: &generation, Examination: &examined,
	}, true)
	if reply.ExaminationId == nil || *reply.ExaminationId != dispatch.InvocationId || !slices.Equal(reply.CitedEvidence, examined.CitedEvidence) || !slices.Equal(reply.Gaps, examined.Gaps) {
		t.Fatalf("partial examination reply = %#v", reply)
	}
	if retained == nil || retained.Examined.SnapshotId != examined.SnapshotId || retained.Examined.Scope != examined.Scope ||
		retained.Examined.Accessible != examined.Accessible || retained.Examined.ClearScope != examined.ClearScope ||
		!slices.Equal(retained.Examined.CitedEvidence, examined.CitedEvidence) || !slices.Equal(retained.Examined.Gaps, examined.Gaps) {
		t.Fatalf("partial examination was not retained exactly: %#v", retained)
	}
}

func TestMilestone5UC14BlockedExaminationWithholdsUnsupportedEvidence(t *testing.T) {
	for _, sample := range []struct {
		name        string
		accessible  bool
		clearScope  bool
		clarifyWith string
	}{
		{name: "inaccessible revision", accessible: false, clearScope: true, clarifyWith: "Requested snapshot inaccessible. Supply access to the requested snapshot."},
		{name: "ambiguous scope", accessible: true, clearScope: false, clarifyWith: "Ambiguous scope. Identify the intended code elements."},
	} {
		t.Run(sample.name, func(t *testing.T) {
			dispatch, scope := milestone5UC14ExaminationDispatch("invocation-blocked", "services/billing")
			generation := "graph-generation-42"
			examined := brokercontracts.Examination{
				SnapshotId: scope.SnapshotId,
				Scope:      "services/billing",
				Accessible: sample.accessible,
				ClearScope: sample.clearScope,
				CitedEvidence: modelvalue.List[string]{
					"snapshot-other:src/other/surface.go:1-99 unsupported content that must remain unattributed",
				},
				Gaps: modelvalue.List[string]{"provider supplied a candidate that cannot be attributed to this request"},
			}
			reply, _, retained := runMilestone5UC14Examination(t, dispatch, brokercontracts.RepositoryEvidenceResult{
				Scope: scope, GraphGeneration: &generation, Examination: &examined,
			}, false)
			if reply.ExaminationId != nil || len(reply.CitedEvidence) != 0 {
				t.Fatalf("blocked examination attributed unsupported evidence: %#v", reply)
			}
			if !slices.Contains(reply.Clarification, sample.clarifyWith) {
				t.Fatalf("blocked reply clarification = %v, want %q", reply.Clarification, sample.clarifyWith)
			}
			if retained != nil {
				t.Fatalf("blocked examination was persisted: %#v", retained)
			}
		})
	}
}

func milestone5UC14ExaminationDispatch(invocationID, scopeText string) (brokercontracts.WorkflowDispatch, brokercontracts.EvidenceScope) {
	scope := brokercontracts.EvidenceScope{ProjectId: "project-uc14", SnapshotId: "snapshot-42"}
	return brokercontracts.WorkflowDispatch{
		InvocationId: invocationID,
		Caller:       contracts.AuthenticatedCaller{PrincipalId: "agent-uc14", ProjectId: scope.ProjectId, Role: contracts.CallerRoleAgent},
		Request: contracts.ExamineCodebase{
			Repository: contracts.SnapshotSelection{SnapshotKey: "opaque-requested-snapshot"},
			Scope:      &scopeText,
		},
		RepositoryEvidenceScope: &scope,
	}, scope
}

func runMilestone5UC14Examination(t *testing.T, dispatch brokercontracts.WorkflowDispatch, observation brokercontracts.RepositoryEvidenceResult, wantRetained bool) (contracts.ExaminationReply, *brokercontracts.RepositoryEvidenceCall, *brokercontracts.RetainedExamination) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- dispatch
	close(dispatches)
	requests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
	evidence := make(chan *brokercontracts.RepositoryEvidenceResult, 1)
	updates := make(chan *brokercontracts.ProjectRecordUpdate, 1)
	commits := make(chan *brokercontracts.StoreReceipt, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	done := make(chan error, 1)
	go func() {
		done <- codeevidence.RunExaminationOwner(ctx, brokercontracts.WorkflowDispatchPort{
			Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: evidence,
			RecordUpdate: updates, CommitReceipt: commits,
		})
	}()

	var call *brokercontracts.RepositoryEvidenceCall
	select {
	case call = <-requests:
	case err := <-done:
		t.Fatalf("examination owner ended before requesting repository evidence: %v", err)
	case <-ctx.Done():
		t.Fatal("examination owner did not request repository evidence")
	}
	call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "gateway-evidence-1"}
	observation.Exchange = call.Exchange
	evidence <- &observation

	var retained *brokercontracts.RetainedExamination
	var stagedResult *brokercontracts.StagedWorkflowResult
	if wantRetained {
		var update *brokercontracts.ProjectRecordUpdate
		select {
		case update = <-updates:
		case early := <-staged:
			t.Fatalf("examination reply preceded protected record commit: %#v", early)
		case err := <-done:
			t.Fatalf("examination owner ended before retaining evidence: %v", err)
		case <-ctx.Done():
			t.Fatal("examination owner did not retain evidence")
		}
		if update == nil || update.Examination == nil {
			t.Fatalf("record update = %#v, want retained examination", update)
		}
		copy := *update.Examination
		retained = &copy
		commits <- &brokercontracts.StoreReceipt{Committed: true}
	} else {
		select {
		case update := <-updates:
			t.Fatalf("blocked examination requested persistence: %#v", update)
		case stagedResult = <-staged:
		case err := <-done:
			t.Fatalf("examination owner ended before staging blocked reply: %v", err)
		case <-ctx.Done():
			t.Fatal("examination owner did not stage blocked reply")
		}
	}

	if wantRetained {
		select {
		case stagedResult = <-staged:
		case err := <-done:
			t.Fatalf("examination owner ended before staging reply: %v", err)
		case <-ctx.Done():
			t.Fatal("examination owner did not stage reply after record commit")
		}
	}
	if stagedResult == nil || len(stagedResult.Effects) != 0 {
		t.Fatalf("staged examination result = %#v", stagedResult)
	}
	reply, ok := stagedResult.Reply.(contracts.ExaminationReply)
	if !ok {
		t.Fatalf("staged reply type = %T, want ExaminationReply", stagedResult.Reply)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("examination owner failed after staging reply: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("examination owner did not return after staging reply")
	}
	return reply, call, retained
}
