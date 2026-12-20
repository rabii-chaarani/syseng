package verification_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const designOperation = "syseng_design"
const designInvocation = "design-42"
const question = "required needs information is missing"

func designGate(t *testing.T) (*operationgateway.OperationGateway, contracts.AgentDispatch, brokercontracts.StoredAttemptPolicy, <-chan *brokercontracts.RecordSelection) {
	t.Helper()
	questionPayload := "Design a passive airflow monitor."
	attempt := agentAttempt("native-design-3", designOperation)
	fingerprint := fmt.Sprintf("%x", sha256.Sum256([]byte(designOperation+"\x00"+`{"problemInput":{"text":"Design a passive airflow monitor.","supportingMaterialReferences":[]}}`)))
	attempt.Operation, attempt.RequestFingerprint = designOperation, &fingerprint
	policy := storedPolicy(attempt, true)
	policy.RequiredTool, policy.Step, policy.RequiredStep = designOperation, "Design", "Design"
	gate, _, _, reads := ownerFor(t, attempt, &brokercontracts.ProjectRecordsResult{Policy: &policy}, true)
	gate.ToolAvailable = func(_ context.Context, tool string) (bool, error) { return tool == designOperation, nil }
	gate.BindAgentCall = func(call contracts.AgentCall) (string, string, error) {
		typed := call.(contracts.DesignCall)
		if typed.ProblemInput.Text == nil || *typed.ProblemInput.Text != questionPayload {
			return designOperation, "changed-draft-fingerprint", nil
		}
		return designOperation, fingerprint, nil
	}
	return gate, contracts.AgentDispatch{Attempt: attempt,
		Request: contracts.DesignCall{ProblemInput: &contracts.DesignInput{Text: &questionPayload}}}, policy, reads
}

func TestUC01DesignAdmissionRejectsUnmatchedObservationsBeforeRecords(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*contracts.AgentAttempt, *contracts.AgentDispatch)
	}{
		{"unverified observer", func(observed *contracts.AgentAttempt, _ *contracts.AgentDispatch) {
			*observed = contracts.AgentAttempt{}
		}},
		{"stale invocation", func(observed *contracts.AgentAttempt, _ *contracts.AgentDispatch) {
			observed.AttemptId = "prior-session"
		}},
		{"foreign project", func(observed *contracts.AgentAttempt, _ *contracts.AgentDispatch) {
			observed.Caller.ProjectId = "foreign"
		}},
		{"changed canonical call", func(_ *contracts.AgentAttempt, dispatch *contracts.AgentDispatch) {
			changed := "different problem"
			dispatch.Request = contracts.DesignCall{ProblemInput: &contracts.DesignInput{Text: &changed}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gate, dispatch, _, reads := designGate(t)
			observed := dispatch.Attempt
			tc.change(&observed, &dispatch)
			admitted, report, err := gate.AdmitDesignPublication(t.Context(), observed, dispatch, designInvocation)
			if err != nil || admitted != nil || report.Decision == "passed" || len(reads) != 0 {
				t.Fatalf("unmatched observation reached Records or admission: %v %+v %v reads=%d", admitted, report, err, len(reads))
			}
		})
	}
}

func TestUC01DesignPolicyAdvanceRetiresExactStagedQuestion(t *testing.T) {
	gate, dispatch, policy, reads := designGate(t)
	admitted, report, err := gate.AdmitDesignPublication(t.Context(), dispatch.Attempt, dispatch, designInvocation)
	if admitted == nil || err != nil || report.Decision != "passed" {
		t.Fatalf("admission=%v report=%+v error=%v", admitted, report, err)
	}
	assertPolicySelection(t, <-reads, dispatch.Attempt)
	policy.StepPermits = false
	policy.PolicyRevision = "revoked-after-admission"
	fence := scopedFence(func(ctx context.Context, actual contracts.AgentAttempt, use func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error) {
		if actual.AttemptId != dispatch.Attempt.AttemptId || actual.Operation != designOperation {
			t.Fatalf("unexpected effect fence identity: %+v", actual)
		}
		return true, use(ctx, policy)
	})
	canonical := `{"invocationId":"design-42","reply":{"outcome":"question","reason":"required needs information is missing"}}`
	staged := &brokercontracts.StagedWorkflowResult{
		Reply: contracts.DesignReply{Outcome: contracts.UC01OutcomeQuestion, Reason: question},
		Effects: []brokercontracts.StagedEffect{{EffectId: "publishReply:" + designInvocation,
			Kind: brokercontracts.EffectKindPublishReply, Target: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(canonical)))}},
	}
	writer := func(context.Context, []byte) (operationgateway.SourceWriteDisposition, error) {
		t.Fatal("revoked design publication reached protected writer")
		return operationgateway.SourceWriteDisposition{}, nil
	}
	outcome, err := admitted.PublishNative(t.Context(), staged, fence, writer)
	if outcome != "stale pass" || err != nil || admitted.Evidence().CurrentRevision != policy.PolicyRevision {
		t.Fatalf("unexpected revoked publication outcome=%q err=%v evidence=%+v", outcome, err, admitted.Evidence())
	}
	if _, err := admitted.PublishNative(t.Context(), staged, fence, writer); err == nil {
		t.Fatal("revoked publication can be replayed")
	}
}
