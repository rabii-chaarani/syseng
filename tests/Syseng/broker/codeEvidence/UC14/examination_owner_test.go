package verification_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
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

func TestMilestone5UC14ExaminationRejectsUnqualifiedCitationsAndPreservesProviderGaps(t *testing.T) {
	dispatch, scope := milestone5UC14ExaminationDispatch("invocation-citation-boundary", "services/billing")
	generation := "graph-generation-42"
	examined := brokercontracts.Examination{
		SnapshotId: scope.SnapshotId,
		Scope:      "services/billing",
		Accessible: true,
		ClearScope: true,
		CitedEvidence: modelvalue.List[string]{
			"snapshot-42:services/billing/src/handler.go:9 routes billing requests through the policy check",
			"snapshot-42:services/billing/../secrets.go:1 unrelated source outside billing",
			"snapshot-42:services/billing/src/missing-line.go: citation without a source line",
			"snapshot-42:services/billing/:1 citation without a source path",
		},
		Gaps: modelvalue.List[string]{"runtime retry behavior is unresolved; provide deployed configuration and an execution trace"},
	}
	providerGap := "test evidence is incomplete; provide the missing test execution receipt"
	reply, _, _ := runMilestone5UC14Examination(t, dispatch, brokercontracts.RepositoryEvidenceResult{
		Scope: scope, GraphGeneration: &generation, Examination: &examined,
		Gaps: modelvalue.List[string]{providerGap},
	}, true)
	wantEvidence := modelvalue.List[string]{examined.CitedEvidence[0]}
	wantGaps := modelvalue.List[string]{
		examined.Gaps[0], providerGap,
		"An evidence item lacked a source reference for the requested snapshot and scope; provide a qualified source citation.",
	}
	if !slices.Equal(reply.CitedEvidence, wantEvidence) || !slices.Equal(reply.Gaps, wantGaps) {
		t.Fatalf("citation-qualified examination evidence=%v gaps=%v, want evidence=%v gaps=%v", reply.CitedEvidence, reply.Gaps, wantEvidence, wantGaps)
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

func TestMilestone5UC14ValidatesExactDraftsInOrderAndRetainsDuplicates(t *testing.T) {
	drafts := modelvalue.Nonempty[string]{
		"package Billing { action def Route { then decide policy; } }",
		"package Billing { action def Route { then decide policy; if allowed then accept; else reject; } }",
		"package Billing { action def Route { then decide policy; } }",
	}
	dispatch, scope := milestone5UC14ValidationDispatch("exam-validation-1", drafts)
	retained := milestone5UC14RetainedExamination(dispatch, scope, "services/billing")
	location := "model/SubmittedDraft.sysml:1:32"
	observations := []brokercontracts.ModelEvidenceResult{
		{Scope: scope, Diagnostics: &brokercontracts.ModelDiagnostics{Entries: modelvalue.List[brokercontracts.ModelDiagnostic]{{Severity: "error", Text: "unresolved policy branch", SourceLocation: &location}}}},
		{Scope: scope},
		{Scope: scope, Diagnostics: &brokercontracts.ModelDiagnostics{Entries: modelvalue.List[brokercontracts.ModelDiagnostic]{{Severity: "error", Text: "unresolved policy branch", SourceLocation: &location}}}},
	}

	reply, calls := runMilestone5UC14Validation(t, dispatch, retained, observations)
	if reply.Clarification != nil || len(reply.Receipts) != len(drafts) {
		t.Fatalf("draft validation reply = %#v", reply)
	}
	wantStatuses := modelvalue.List[string]{"failed", "passed", "failed"}
	for index, receipt := range reply.Receipts {
		if receipt.Contents != drafts[index] || receipt.Status != wantStatuses[index] {
			t.Errorf("receipt %d = %#v, want exact draft and status %q", index, receipt, wantStatuses[index])
		}
	}
	if len(calls) != len(drafts) {
		t.Fatalf("model validation calls = %d, want %d", len(calls), len(drafts))
	}
	for index, call := range calls {
		if call.Scope != scope || call.ModelEntry != "model/system_model.sysml" || call.Operation != brokercontracts.ModelEvidenceOperationValidate ||
			len(call.Draft) != 1 || call.Draft[0].Contents != drafts[index] || call.Exchange == nil || call.Exchange.RequestId == "" {
			t.Errorf("model validation call %d = %#v", index, call)
		}
	}
}

func TestMilestone5UC14ValidationRetainsFindingsOnInterruptedCheck(t *testing.T) {
	drafts := modelvalue.Nonempty[string]{"package Billing { action def Route { then decide policy; } }"}
	dispatch, scope := milestone5UC14ValidationDispatch("exam-interrupted-1", drafts)
	retained := milestone5UC14RetainedExamination(dispatch, scope, "services/billing")
	location := "model/SubmittedDraft.sysml:1:32"
	blocker := "OpenSysML validation was interrupted after reporting the policy finding"
	reply, calls := runMilestone5UC14Validation(t, dispatch, retained, []brokercontracts.ModelEvidenceResult{{
		Scope: scope,
		Diagnostics: &brokercontracts.ModelDiagnostics{Entries: modelvalue.List[brokercontracts.ModelDiagnostic]{
			{Severity: "warning", Text: "policy branch is unresolved", SourceLocation: &location},
		}},
		Blocker: &blocker,
	}})
	if len(calls) != 1 || len(reply.Receipts) != 1 {
		t.Fatalf("interrupted validation calls=%d reply=%#v", len(calls), reply)
	}
	receipt := reply.Receipts[0]
	if receipt.Contents != drafts[0] || receipt.Status != "incomplete" || receipt.Blocker == nil || *receipt.Blocker != blocker || !strings.Contains(strings.Join(receipt.Findings, " "), "policy branch is unresolved") {
		t.Fatalf("interrupted draft receipt = %#v", receipt)
	}
}

func TestMilestone5UC14ValidationDoesNotPassAStaleDraftObservation(t *testing.T) {
	drafts := modelvalue.Nonempty[string]{"package Billing { action def Route { then decide policy; } }"}
	dispatch, scope := milestone5UC14ValidationDispatch("exam-stale-observation-1", drafts)
	retained := milestone5UC14RetainedExamination(dispatch, scope, "services/billing")
	staleFingerprint := "different-draft-fingerprint"
	reply, calls := runMilestone5UC14Validation(t, dispatch, retained, []brokercontracts.ModelEvidenceResult{{
		Scope: scope, DraftFingerprint: &staleFingerprint,
	}})
	if len(calls) != 1 || len(reply.Receipts) != 1 {
		t.Fatalf("stale observation calls=%d reply=%#v", len(calls), reply)
	}
	receipt := reply.Receipts[0]
	if receipt.Contents != drafts[0] || receipt.Status != "incomplete" || receipt.Blocker == nil || !strings.Contains(*receipt.Blocker, "exact submitted draft") {
		t.Fatalf("stale draft observation receipt = %#v", receipt)
	}
}

func TestMilestone5UC14ValidationRejectsMismatchedProtectedExamination(t *testing.T) {
	drafts := modelvalue.Nonempty[string]{"package Billing { action def Route { then decide policy; } }"}
	dispatch, scope := milestone5UC14ValidationDispatch("exam-requested-1", drafts)
	retained := milestone5UC14RetainedExamination(dispatch, scope, "services/billing")
	retained.ExaminationId = "exam-other-1"
	reply, calls := runMilestone5UC14Validation(t, dispatch, retained, nil)
	if len(calls) != 0 || len(reply.Receipts) != 0 || len(reply.Clarification) == 0 {
		t.Fatalf("mismatched examination reply = %#v, model calls=%d", reply, len(calls))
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

func milestone5UC14ValidationDispatch(examinationID string, drafts modelvalue.Nonempty[string]) (brokercontracts.WorkflowDispatch, brokercontracts.EvidenceScope) {
	scope := brokercontracts.EvidenceScope{ProjectId: "project-uc14", SnapshotId: "snapshot-42"}
	return brokercontracts.WorkflowDispatch{
		InvocationId: "validation-" + examinationID,
		Caller:       contracts.AuthenticatedCaller{PrincipalId: "agent-uc14", ProjectId: scope.ProjectId, Role: contracts.CallerRoleAgent},
		Request:      contracts.ValidateDrafts{ExaminationId: examinationID, Drafts: drafts},
		ModelEvidenceSelection: &brokercontracts.BoundModelSelection{
			Scope: scope, ModelEntry: "model/system_model.sysml",
		},
		RepositoryEvidenceScope: &scope,
	}, scope
}

func milestone5UC14RetainedExamination(dispatch brokercontracts.WorkflowDispatch, scope brokercontracts.EvidenceScope, scopeText string) *brokercontracts.RetainedExamination {
	return &brokercontracts.RetainedExamination{
		ExaminationId: dispatch.Request.(contracts.ValidateDrafts).ExaminationId,
		Caller:        dispatch.Caller,
		Examined: brokercontracts.Examination{
			SnapshotId: scope.SnapshotId, Scope: scopeText, Accessible: true, ClearScope: true,
			CitedEvidence: modelvalue.List[string]{"snapshot-42:services/billing/src/handler.go:1 routes a request"},
		},
	}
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

func runMilestone5UC14Validation(t *testing.T, dispatch brokercontracts.WorkflowDispatch, retained *brokercontracts.RetainedExamination, observations []brokercontracts.ModelEvidenceResult) (contracts.DraftValidationReply, []*brokercontracts.ModelEvidenceCall) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- dispatch
	close(dispatches)
	selections := make(chan *brokercontracts.RecordSelection, 1)
	records := make(chan *brokercontracts.ProjectRecordsResult, 1)
	modelRequests := make(chan *brokercontracts.ModelEvidenceCall, len(observations)+1)
	modelResults := make(chan *brokercontracts.ModelEvidenceResult, len(observations)+1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	done := make(chan error, 1)
	go func() {
		done <- codeevidence.RunExaminationOwner(ctx, brokercontracts.WorkflowDispatchPort{
			Dispatch: dispatches, Staged: staged,
			RecordSelection: selections, ProjectRecords: records,
			ModelRequest: modelRequests, ModelEvidence: modelResults,
		})
	}()

	var selection *brokercontracts.RecordSelection
	select {
	case selection = <-selections:
	case err := <-done:
		t.Fatalf("validation owner ended before reading protected examination: %v", err)
	case <-ctx.Done():
		t.Fatal("validation owner did not read the protected examination")
	}
	request := dispatch.Request.(contracts.ValidateDrafts)
	if selection == nil || selection.Caller != dispatch.Caller || selection.ExaminationId == nil || *selection.ExaminationId != request.ExaminationId {
		t.Fatalf("protected record selection = %#v", selection)
	}
	records <- &brokercontracts.ProjectRecordsResult{Examination: retained}

	calls := make([]*brokercontracts.ModelEvidenceCall, 0, len(observations))
	for index, observation := range observations {
		var call *brokercontracts.ModelEvidenceCall
		select {
		case call = <-modelRequests:
		case early := <-staged:
			t.Fatalf("validation reply preceded model check %d: %#v", index, early)
		case err := <-done:
			t.Fatalf("validation owner ended before model check %d: %v", index, err)
		case <-ctx.Done():
			t.Fatalf("validation owner did not issue model check %d", index)
		}
		call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: fmt.Sprintf("validation-call-%d", index+1)}
		observation.Exchange = call.Exchange
		if observation.DraftFingerprint == nil && len(call.Draft) > 0 {
			fingerprint := milestone5UC14DraftFingerprint(call.Draft)
			observation.DraftFingerprint = &fingerprint
		}
		modelResults <- &observation
		calls = append(calls, call)
	}
	var stagedResult *brokercontracts.StagedWorkflowResult
	select {
	case stagedResult = <-staged:
	case err := <-done:
		t.Fatalf("validation owner ended before staging reply: %v", err)
	case <-ctx.Done():
		t.Fatal("validation owner did not stage reply")
	}
	if stagedResult == nil || len(stagedResult.Effects) != 0 {
		t.Fatalf("staged validation result = %#v", stagedResult)
	}
	reply, ok := stagedResult.Reply.(contracts.DraftValidationReply)
	if !ok {
		t.Fatalf("staged validation reply type = %T, want DraftValidationReply", stagedResult.Reply)
	}
	select {
	case unexpected := <-modelRequests:
		t.Fatalf("validation owner issued an extra model request: %#v", unexpected)
	default:
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("validation owner failed after staging reply: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("validation owner did not return after staging reply")
	}
	return reply, calls
}

func milestone5UC14DraftFingerprint(draft modelvalue.List[brokercontracts.SourceFile]) string {
	data, err := json.Marshal(draft)
	if err != nil {
		panic(err)
	}
	fingerprint := sha256.Sum256(data)
	return hex.EncodeToString(fingerprint[:])
}
