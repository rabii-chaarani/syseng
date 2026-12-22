package designcontrol

import (
	"context"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestDraftFailureRequiresDetailedFindings(t *testing.T) {
	blank := " "
	for _, entries := range [][]bc.ModelDiagnostic{nil, {{Text: "rule"}}, {{Text: "rule", SourceLocation: &blank}}} {
		if got := draftFailure(&bc.ModelDiagnostics{Entries: entries}); got.Outcome != api.UC01OutcomeUnavailable || got.Offered != nil {
			t.Errorf("missing detail produced %s", got.Outcome)
		}
	}
}

func TestObservedTimeoutRequiresCurrentValidation(t *testing.T) {
	x := bc.EvidenceExchange{InvocationId: "original", RequestId: "verify"}
	reg := bc.UC01DraftValidationRegistration{Validation: bc.UC01DraftValidationIdentity{AttemptId: "check", Sequence: 1}}
	reg.Source.Revision = api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "key", Fingerprint: "draft"}
	request := bc.UC01RegisteredDraftValidation{Exchange: x, Registration: reg, RegisteredDesignVersion: "v1"}
	receipt := bc.UC01DraftValidationRegistrationReceipt{Registration: reg}
	q := bc.ModelEvidenceCall{Exchange: &x, RegisteredDraftValidation: &request}
	evidence := bc.UC01RegisteredDraftValidationEvidence{Request: request, Observed: bc.UC01ValidationAttempt{AttemptId: "check", Sequence: 1, Checked: reg.Source.Revision, Disposition: bc.UC01ValidationStateTimedOut}}
	result := bc.ModelEvidenceResult{RegisteredDraftValidation: &evidence, Exchange: &x, DraftFingerprint: &reg.Source.Revision.Fingerprint}
	check := func(ctx context.Context, want api.UC01Outcome) {
		t.Helper()
		stage, state := checkedValidation(ctx, &receipt, q, result)
		if state != nil || stage.Offered != nil || stage.Outcome != want {
			t.Fatalf("timeout outcome=%v want=%v", stage.Outcome, want)
		}
	}
	check(t.Context(), api.UC01OutcomeTimedOut)
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	check(canceled, api.UC01OutcomeUnavailable)
	evidence.Observed.AttemptId = "other"
	check(t.Context(), api.UC01OutcomeUnavailable)
}
