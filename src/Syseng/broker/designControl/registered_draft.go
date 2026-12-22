package designcontrol

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// CheckRegisteredDraft consumes the protected read-back and an invocation-local
// ModelEvidence peer. The returned offer remains private until the gateway
// rechecks currentness at presentation.
func CheckRegisteredDraft(ctx context.Context, observation bc.UC01DraftRegistrationObservation, exchange bc.EvidenceExchange, peer bc.ModelEvidencePortPeer) owner.UC01StageReview {
	stage, _ := CheckRegisteredReview(ctx, observation, exchange, peer)
	return stage
}

// CheckRegisteredReview also retains the actual passing attempt for the
// protected transaction. Only its authority can bind the reviewer.
func CheckRegisteredReview(ctx context.Context, observation bc.UC01DraftRegistrationObservation, exchange bc.EvidenceExchange, peer bc.ModelEvidencePortPeer) (owner.UC01StageReview, *CheckedReview) {
	blocked := owner.UC01StageReview{Outcome: api.UC01OutcomeUnavailable, Reason: "current validation evidence is incomplete"}
	if !currentRegistration(observation, exchange) || peer.Request == nil || peer.Result == nil {
		return blocked, nil
	}
	receipt := observation.Receipt
	reg := receipt.Registration
	request := bc.UC01RegisteredDraftValidation{Registration: reg, Exchange: exchange, RegisteredDesignVersion: *receipt.RegisteredDesignVersion}
	call := bc.ModelEvidenceCall{Operation: bc.ModelEvidenceOperationValidate, Scope: reg.Source.Base.Scope, ModelEntry: reg.Source.Base.ModelEntry, Exchange: &exchange, RegisteredDraftValidation: &request}
	return checkedValidation(ctx, receipt, call, observeValidation(ctx, peer, call))
}

func checkedValidation(ctx context.Context, receipt *bc.UC01DraftValidationRegistrationReceipt, call bc.ModelEvidenceCall, result bc.ModelEvidenceResult) (owner.UC01StageReview, *CheckedReview) {
	blocked := owner.UC01StageReview{Outcome: api.UC01OutcomeUnavailable, Reason: "current validation evidence is incomplete"}
	request, exchange, reg := *call.RegisteredDraftValidation, *call.Exchange, receipt.Registration
	if ctx.Err() == context.DeadlineExceeded {
		return owner.UC01StageReview{Outcome: api.UC01OutcomeTimedOut, Reason: "draft validation timed out"}, nil
	}
	evidence := result.RegisteredDraftValidation
	if ctx.Err() != nil || result.Blocker != nil || result.Scope != call.Scope || result.Exchange == nil || *result.Exchange != exchange || result.DraftFingerprint == nil || *result.DraftFingerprint != reg.Source.Revision.Fingerprint || evidence == nil || !reflect.DeepEqual(evidence.Request, request) {
		return blocked, nil
	}
	attempt := evidence.Observed
	if attempt.AttemptId != reg.Validation.AttemptId || attempt.Sequence != reg.Validation.Sequence || attempt.Checked != reg.Source.Revision || !slices.Equal(attempt.CheckedInputs, reg.Source.ObservedInputs) {
		return blocked, nil
	}
	if attempt.Disposition == bc.UC01ValidationStateTimedOut {
		return owner.UC01StageReview{Outcome: api.UC01OutcomeTimedOut, Reason: "draft validation timed out"}, nil
	}
	if attempt.Disposition == bc.UC01ValidationStateFailed && result.Diagnostics != nil && attempt.Completed != nil &&
		!attempt.Completed.ChecksPassed && attempt.Completed.Sequence == attempt.Sequence && attempt.Completed.DraftFingerprint == attempt.Checked.Fingerprint {
		return draftFailure(result.Diagnostics), nil
	}
	if receipt.RegisteredLedger == nil {
		return blocked, nil
	}
	review := CheckedReview{Ledger: *receipt.RegisteredLedger, Validation: attempt}
	offer := review.currentOffer()
	if offer == nil || result.Diagnostics != nil {
		return blocked, nil
	}
	// The returned stage, transaction and registered read-back must not
	// share editable slices or optional fields.
	data, err := json.Marshal(review)
	var retained, projected CheckedReview
	if err != nil || json.Unmarshal(data, &retained) != nil || json.Unmarshal(data, &projected) != nil {
		return blocked, nil
	}
	return owner.UC01StageReview{Outcome: api.UC01OutcomeQuestion, Reason: "awaiting an engineer response", Current: projected.Ledger, Offered: offer, CheckEvidence: &owner.UC01CheckResult{Outcome: api.UC01OutcomeAccepted}}, &retained
}

func currentRegistration(o bc.UC01DraftRegistrationObservation, x bc.EvidenceExchange) bool {
	r := o.Receipt
	if r == nil || r.Disposition != bc.UC01DraftRegistrationDispositionRegistered || r.RegisteredLedger == nil || r.RegisteredDesignVersion == nil || o.CurrentDesignVersion == nil || *r.RegisteredDesignVersion != *o.CurrentDesignVersion || !reflect.DeepEqual(o.Request.Registration, r.Registration) {
		return false
	}
	read, reg := o.Request.Exchange, r.Registration.Exchange
	return identified(x.InvocationId, x.RequestId, read.RequestId, reg.RequestId) && x.InvocationId == read.InvocationId && x.InvocationId == reg.InvocationId && read != reg && x != read && x != reg
}

func observeValidation(ctx context.Context, peer bc.ModelEvidencePortPeer, call bc.ModelEvidenceCall) bc.ModelEvidenceResult {
	if ctx.Err() != nil {
		return bc.ModelEvidenceResult{}
	}
	select {
	case <-ctx.Done():
		return bc.ModelEvidenceResult{}
	case peer.Request <- call:
	}
	select {
	case <-ctx.Done():
		return bc.ModelEvidenceResult{}
	case result := <-peer.Result:
		return result
	}
}

func draftFailure(diagnostics *bc.ModelDiagnostics) owner.UC01StageReview {
	incomplete := owner.UC01StageReview{Outcome: api.UC01OutcomeUnavailable, Reason: "current validation evidence is incomplete"}
	if diagnostics == nil || len(diagnostics.Entries) == 0 {
		return incomplete
	}
	checks := owner.UC01CheckResult{Outcome: api.UC01OutcomeFailed, Reason: "applicable draft checks failed", Recipients: []bc.UC01Actor{bc.UC01ActorEngineer, bc.UC01ActorAgent}}
	for _, diagnostic := range diagnostics.Entries {
		if diagnostic.SourceLocation == nil || !identified(diagnostic.Text, *diagnostic.SourceLocation) {
			return incomplete
		}
		last := len(checks.Findings) - 1
		if last < 0 || checks.Findings[last].Rule != diagnostic.Text {
			checks.Findings = append(checks.Findings, owner.ValidationFinding{Rule: diagnostic.Text})
			last++
		}
		checks.Findings[last].AffectedElements = append(checks.Findings[last].AffectedElements, *diagnostic.SourceLocation)
	}
	return owner.UC01StageReview{Outcome: checks.Outcome, Reason: checks.Reason, CheckEvidence: &checks}
}
