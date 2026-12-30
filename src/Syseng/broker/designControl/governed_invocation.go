package designcontrol

import (
	"context"
	"crypto/rand"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type observedRecords interface {
	DraftRecords
	DraftRules(context.Context, api.AgentAttempt, bc.UC01AffectedDraft, first.Check) (bc.UC01DraftPolicyIdentity, bc.UC01EditRules, error)
	CommitObserved(context.Context, api.AgentAttempt, designwork.Observation, bc.UC01DraftEffectBinding, bc.ProjectRecordUpdate, func() first.Check) (bc.UC01DraftEffectReceipt, error)
	ReadCommitted(context.Context, api.AgentAttempt, string, bc.UC01DraftEffectReceipt, first.Check) (*bc.UC01WorkingDraftSource, bc.UC01ReviewLedger, error)
}

type draftRun struct {
	records         observedRecords
	admission       *designwork.DraftAdmission
	attempt         api.AgentAttempt
	check           func() first.Check
	exchange        func() bc.EvidenceExchange
	work            designwork.Observation
	head            designwork.Head
	affected        bc.EvidenceExchange
	event           owner.UC01GovernedDraftInvocation
	call            owner.UC01ReviewCall
	rules           bc.UC01DraftRuleEvidence
	effect          owner.UC01PreparedDraftEffect
	receipt         bc.UC01DraftEffectReceipt
	settled         owner.UC01SettledDraftReview
	source          bc.UC01WorkingDraftSource
	registration    bc.UC01DraftValidationRegistration
	selection       bc.UC01DraftRegistrationRead
	read            *bc.UC01DraftRegistrationObservation
	peer            bc.ModelEvidencePortPeer
	validation      bc.UC01RegisteredDraftValidation
	checked         *CheckedReview
	stage           owner.UC01StageReview
	writeErr        error
	registrationErr error
}

func (d GovernedDesign) runDraft(ctx context.Context, a api.AgentAttempt, call api.DesignCall, h designwork.Head, o designwork.Observation, affected bc.EvidenceExchange, exchange func() bc.EvidenceExchange, session designwork.Session, check func() first.Check) (owner.UC01StageReview, ReviewTransaction, bc.UC01DraftWriteDisposition, error) {
	records, ok := d.Records.(observedRecords)
	if !ok || h.Read.Schedule == nil {
		return owner.UC01StageReview{}, nil, bc.UC01DraftWriteDispositionNoAttempt, errDesignUnavailable
	}
	r := draftRun{records: records, attempt: a, check: check, exchange: exchange, head: h, work: o, peer: session.Validation, admission: d.Admission, affected: affected}
	r.receipt.Write = bc.UC01DraftWriteDispositionNoAttempt
	r.event = owner.UC01GovernedDraftInvocation{Caller: a.Caller, AgentAttemptId: a.AttemptId, Proposal: *call.Draft, Preparation: h.Read.Request}
	if !r.prepareReview() {
		return r.stage, nil, r.receipt.Write, errDesignUnavailable
	}
	stage, err := r.execute(ctx)
	if err != nil || r.checked == nil {
		return stage, nil, r.receipt.Write, err
	}
	return stage, RegisteredReviewTransaction(r.registration, r.checked.Validation, records.Review), r.receipt.Write, nil
}

func (r *draftRun) prepareReview() bool {
	h, d := r.head, r.work.Draft
	plan := owner.UC01StageWorkPlan{Candidate: d, Prior: h.Read.Predecessor, Discussion: owner.UC01StageDiscussion{Material: d.AuthoringMaterial},
		Edit:       &owner.UC01EditEvidence{TouchedSlices: r.work.Work.TouchedSlices},
		Validation: bc.UC01ValidationAttempt{AttemptId: rand.Text(), Sequence: max(0, h.Ledger.LastValidationSequence) + 1, Checked: d.Revision, CheckedInputs: d.Inputs, Disposition: bc.UC01ValidationStateUnavailable}}
	r.call = owner.UC01ReviewCall{Plan: plan, Order: h.Read.Schedule.EffectiveOrder, Current: h.Ledger, ExpectedStage: h.Read.CurrentStage, CorrectionRequired: h.Correction != nil}
	basis := d.NeedsBasis
	for i := range h.Ledger.Approved {
		approved := &h.Ledger.Approved[i]
		old := approved.ReviewedOffer.Draft
		if old.Revision.StageName == "Needs" && basis == nil {
			basis = old.NeedsBasis
		}
		if h.Correction != nil && old.Revision == h.Correction.Target {
			r.call.Reopened = approved
		}
	}
	if basis == nil || plan.Validation.Sequence < 1 {
		return false
	}
	r.call.CapturedNeeds = *basis
	return true
}

func (r *draftRun) execute(ctx context.Context) (owner.UC01StageReview, error) {
	var empty owner.UC01StageReview
	providers := modelruntime.Providers{}
	r.bindPreparation(providers)
	r.bindCommit(providers)
	r.bindRegistration(providers)
	r.bindValidation(providers)
	machine, err := NewGovernedDraftInvocation(nil, providers)
	if err != nil {
		return empty, err
	}
	if _, err = machine.Start(ctx); err != nil {
		return empty, err
	}
	snapshot, err := machine.SendUC01GovernedDraftInvocation(ctx, r.event)
	if err != nil {
		return empty, err
	}
	result, err := modelvalue.ToGo[owner.UC01DesignResult](snapshot.Slots["latestResult"], nil)
	if err != nil {
		return empty, err
	}
	if r.writeErr != nil {
		return owner.UC01StageReview{Outcome: result.Outcome, Reason: result.Reason}, r.writeErr
	}
	if result.Outcome == api.UC01OutcomeRejected {
		return empty, designwork.ErrDraftPermissionDenied
	}
	if r.registrationErr != nil && r.read == nil {
		return empty, r.registrationErr
	}
	if ctx.Err() != nil {
		return empty, ctx.Err()
	}
	if result.StageEvidence == nil || result.StageEvidence.LastReview == nil {
		return owner.UC01StageReview{Outcome: result.Outcome, Reason: result.Reason}, errDesignUnavailable
	}
	stage := *result.StageEvidence.LastReview
	if r.checked == nil {
		if r.read == nil || r.read.Receipt == nil || !sameScenarioWireValue(&stage.Current, r.read.Receipt.RegisteredLedger) || stage.Offered != nil {
			return empty, errDesignUnavailable
		}
		// The installed event lacks findings. Only the correlated adapter
		// response can supply the detailed failure for this registered check.
		if r.stage.Outcome == api.UC01OutcomeFailed && r.stage.CheckEvidence != nil {
			stage.Outcome, stage.Reason, stage.CheckEvidence = r.stage.Outcome, r.stage.Reason, r.stage.CheckEvidence
			return stage, nil
		}
		if stage.Outcome == api.UC01OutcomeTimedOut || stage.Outcome == api.UC01OutcomeUnavailable {
			return stage, nil
		}
		return empty, errDesignUnavailable
	}
	if stage.Outcome != api.UC01OutcomeQuestion || stage.Offered == nil || !sameScenarioWireValue(stage.Offered, r.stage.Offered) || !sameScenarioWireValue(stage.Current, r.stage.Current) {
		return empty, errDesignUnavailable
	}
	return stage, nil
}
