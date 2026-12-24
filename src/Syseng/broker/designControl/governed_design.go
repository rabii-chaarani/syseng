package designcontrol

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type DraftRecords interface {
	FinalStatus(context.Context, api.AgentAttempt, first.Check) (api.UC01Outcome, error)
	Assembly(context.Context, api.AgentAttempt, first.Check) (designwork.Head, error)
	DraftHead(context.Context, api.AgentAttempt, bc.UC01DraftPreparationRead, first.Check) (designwork.Head, error)
	Edit(designwork.Observation) func(context.Context, api.AgentAttempt, func() first.Check) (*bc.UC01WorkingDraftSource, error)
	RegistrationVersion(context.Context, api.AgentAttempt, bc.UC01WorkingDraftSource, first.Check) (string, error)
	Register(context.Context, api.AgentAttempt, bc.UC01DraftValidationRegistration, first.Check) error
	ReadRegistration(context.Context, api.AgentAttempt, bc.UC01DraftRegistrationRead, first.Check) (*bc.UC01DraftRegistrationObservation, error)
	Review(context.Context, api.AuthenticatedCaller, bc.UC01DraftValidationRegistration, func(*bc.UC01ReviewLedger, []byte, []string) ([]byte, error)) error
}

// GovernedDesign is scoped to one authenticated invocation. The broker
// supplies the observer, gateway checks and an invocation-local validation port.
type GovernedDesign struct {
	Enabled   bool
	Admission *designwork.DraftAdmission
	Records   DraftRecords
	Open      designwork.Open
}

var errDesignUnavailable = errors.New("governed draft input or authority unavailable")

func (d GovernedDesign) Submit(ctx context.Context, a api.AgentAttempt, call api.DesignCall, check func() first.Check) (owner.UC01StageReview, ReviewTransaction, error) {
	stage, review, _, err := d.SubmitWithDisposition(ctx, a, call, check)
	return stage, review, err
}

func (d GovernedDesign) SubmitWithDisposition(ctx context.Context, a api.AgentAttempt, call api.DesignCall, check func() first.Check) (owner.UC01StageReview, ReviewTransaction, bc.UC01DraftWriteDisposition, error) {
	var empty owner.UC01StageReview
	disposition := bc.UC01DraftWriteDispositionNoAttempt
	p := call.Draft
	if !d.Enabled || check == nil || p == nil || len(p.Files) == 0 || call.Simulation != nil {
		return empty, nil, disposition, errDesignUnavailable
	}
	if d.Records == nil || (d.Open == nil && d.Admission == nil) {
		return empty, nil, disposition, designwork.ErrDraftPrerequisiteMissing
	}
	invocation := rand.Text()
	if d.Admission != nil {
		invocation = d.Admission.Invocation
		if invocation == "" || d.Admission.Forward == nil {
			return empty, nil, disposition, errDesignUnavailable
		}
	}
	exchange := func() bc.EvidenceExchange {
		return bc.EvidenceExchange{InvocationId: invocation, RequestId: rand.Text()}
	}
	h, err := d.Records.DraftHead(ctx, a, bc.UC01DraftPreparationRead{StageName: p.StageName, Exchange: exchange()}, check())
	if err != nil {
		var pending *designwork.PendingFeedback
		if errors.As(err, &pending) && pending.Snapshot == p.BaseRevision {
			reason := "Which decision on the withheld draft needs clarification before revision?"
			if pending.Earlier {
				reason = "Should the engineer reopen the earlier approval before revision?"
			}
			return owner.UC01StageReview{Outcome: api.UC01OutcomeQuestion, Reason: reason, Withheld: true}, nil, disposition, nil
		}
		return empty, nil, disposition, err
	}
	if p.BaseRevision != h.Read.Base.Scope.SnapshotId || h.Read.CurrentStage != p.StageName {
		return empty, nil, disposition, errDesignUnavailable
	}
	if d.Open == nil {
		return empty, nil, disposition, designwork.ErrDraftPrerequisiteMissing
	}
	session, err := d.Open(ctx, h.Sources, p.Files)
	if err != nil {
		return empty, nil, disposition, err
	}
	defer session.Close()
	affected := exchange()
	o, err := observeDraft(ctx, h, call, affected, session)
	if err != nil {
		return empty, nil, disposition, err
	}
	if h.Correction != nil {
		if err := reassessProposal(ctx, h, &o); err != nil {
			return empty, nil, disposition, err
		}
	} else if h.Previous != nil {
		if err := projectPendingRetirement(h, &o); err != nil {
			return empty, nil, disposition, err
		}
	}
	if d.Admission != nil {
		return d.runDraft(ctx, a, call, h, o, affected, exchange, session, check)
	}
	return d.editAndReview(ctx, a, h, o, exchange, session, check)
}

func (d GovernedDesign) editAndReview(ctx context.Context, a api.AgentAttempt, h designwork.Head, o designwork.Observation, exchange func() bc.EvidenceExchange, session designwork.Session, check func() first.Check) (owner.UC01StageReview, ReviewTransaction, bc.UC01DraftWriteDisposition, error) {
	var empty owner.UC01StageReview
	src, disposition, err := editDraftWithDisposition(d.Records, o, ctx, a, check)
	if err != nil {
		return empty, nil, disposition, err
	}
	if disposition != bc.UC01DraftWriteDispositionCommitted || src == nil {
		return empty, nil, disposition, errDesignUnavailable
	}
	version, err := d.Records.RegistrationVersion(ctx, a, *src, check())
	if err != nil {
		return empty, nil, disposition, err
	}
	reg := bc.UC01DraftValidationRegistration{Exchange: exchange(), ExpectedDesignVersion: version, Source: *src, EffectId: rand.Text(), Validation: bc.UC01DraftValidationIdentity{AttemptId: rand.Text(), Sequence: max(1, h.Ledger.LastValidationSequence+1)}}
	if err := d.Records.Register(ctx, a, reg, check()); err != nil {
		return empty, nil, disposition, err
	}
	read, err := d.Records.ReadRegistration(ctx, a, bc.UC01DraftRegistrationRead{Exchange: exchange(), Registration: reg}, check())
	if err != nil || read == nil {
		return empty, nil, disposition, errDesignUnavailable
	}
	stage, state := CheckRegisteredReview(ctx, *read, exchange(), session.Validation)
	if state == nil {
		return stage, nil, disposition, nil
	}
	return stage, RegisteredReviewTransaction(reg, state.Validation, d.Records.Review), disposition, nil
}

func editDraftWithDisposition(records DraftRecords, o designwork.Observation, ctx context.Context, a api.AgentAttempt, check func() first.Check) (*bc.UC01WorkingDraftSource, bc.UC01DraftWriteDisposition, error) {
	if detailed, ok := records.(interface {
		EditWithDisposition(designwork.Observation) func(context.Context, api.AgentAttempt, func() first.Check) (*bc.UC01WorkingDraftSource, bc.UC01DraftWriteDisposition, error)
	}); ok {
		return detailed.EditWithDisposition(o)(ctx, a, check)
	}
	source, err := records.Edit(o)(ctx, a, check)
	if errors.Is(err, designwork.ErrDraftCommittedUnread) {
		return nil, bc.UC01DraftWriteDispositionCommitted, err
	}
	if err != nil {
		return nil, bc.UC01DraftWriteDispositionUnknown, err
	}
	if source == nil {
		return nil, bc.UC01DraftWriteDispositionNoAttempt, errDesignUnavailable
	}
	return source, bc.UC01DraftWriteDispositionCommitted, nil
}

func observeDraft(ctx context.Context, h designwork.Head, call api.DesignCall, x bc.EvidenceExchange, session designwork.Session) (designwork.Observation, error) {
	var o designwork.Observation
	base := h.Read.Base
	q := bc.ModelEvidenceCall{Operation: bc.ModelEvidenceOperationInspectDraftEdit, Scope: base.Scope, ModelEntry: base.ModelEntry, Exchange: &x, Draft: modelvalue.List[bc.SourceFile](call.Draft.Files), DraftReadSet: &h.Read, DraftPredecessor: h.Previous}
	result, inventory := session.Inspect(ctx, q, h.Inventory)
	work := result.AffectedDraft
	if result.Blocker != nil || result.Scope != base.Scope || result.Exchange == nil || *result.Exchange != x || work == nil || work.Candidate.Base != base || work.Candidate.StageName != h.Read.CurrentStage {
		return o, errDesignUnavailable
	}
	rev := api.UC01RevisionBinding{StageName: h.Read.CurrentStage, RevisionKey: rand.Text(), Fingerprint: work.Candidate.Fingerprint}
	draft := api.UC01Draft{DraftId: rand.Text(), Revision: rev, Slices: work.CandidateSlices, Inputs: work.ReadInputs, InputsObserved: true}
	if rev.StageName == "Needs" {
		call.Draft = nil
		_, trace, err := GuidedOpeningDesign(ctx, bc.WorkflowDispatch{InvocationId: x.InvocationId, Request: call})
		if err != nil || trace.Captured == nil || len(draft.Inputs) != 0 {
			return o, errDesignUnavailable
		}
		draft.NeedsBasis = trace.Captured
	} else {
		ledger := h.Ledger
		if h.Correction != nil {
			ledger.Approved = slices.DeleteFunc(slices.Clone(ledger.Approved), func(a bc.UC01ApprovedDraft) bool { return a.ReviewedOffer.Draft.Revision == h.Correction.Target })
		}
		prepared, why := PrepareLaterDraft(h.Read, ledger, draft, owner.UC01StageDiscussion{Material: call.ProblemInput})
		if prepared == nil {
			return o, errors.New(why)
		}
		draft = *prepared
	}
	source := bc.UC01WorkingDraftSource{Base: base, Revision: rev, Overlay: modelvalue.Nonempty[bc.SourceFile](q.Draft), ObservedInputs: work.ReadInputs}
	return designwork.Observation{Inventory: inventory, Work: *work, Draft: draft, Commit: bc.UC01WorkingDraftSourceCommit{ExpectedDesignVersion: h.Version, ExpectedPrevious: h.Read.Predecessor, Source: source}}, nil
}

// The proposed reassessment stays private until Records verifies the
// independently retained decision and publishes the matching edit.
func reassessProposal(ctx context.Context, h designwork.Head, o *designwork.Observation) error {
	var previous registeredReviewState
	if err := json.Unmarshal(h.Correction.Decision, &previous); err != nil {
		return err
	}
	state := previous.CheckedReview
	state.scenarioUpdates = previous.ScenarioUpdates
	state.scenarioRecords = h.ScenarioAgreements
	state.Ledger = h.Ledger
	order := h.Read.Schedule.EffectiveOrder
	affected, err := state.ReassessCommit(ctx, order, o.Draft)
	if err != nil {
		return err
	}
	schedule, err := projectSchedule(order, state.Ledger)
	if err != nil {
		return err
	}
	o.Correction = h.Correction
	o.Reassessed = &state.Ledger
	o.Reassessment = &designwork.Reassessment{Before: h.Ledger, After: state.Ledger, AffectedStages: slices.Clone(affected), ScenarioUpdates: state.scenarioUpdates}
	o.Pending = schedule.PendingStages
	return nil
}

// Replacing an undecided proposal has no withholding decision to reassess.
func projectPendingRetirement(h designwork.Head, o *designwork.Observation) error {
	for i := range h.ScenarioAgreements {
		record := &h.ScenarioAgreements[i]
		if record.RetiredBy != nil || record.Review.Offer.Draft.Revision != h.Previous.Revision {
			continue
		}
		next, ok := designwork.WorkingSuccessor(h.Ledger, *o)
		if !ok {
			return errDesignUnavailable
		}
		updates := projectScenarioSupersession(record, record.Review.Reviewer, h.Ledger, next, nil)
		if updates == nil {
			return errDesignUnavailable
		}
		o.Reassessment = &designwork.Reassessment{Before: h.Ledger, After: next, ScenarioUpdates: updates}
		return nil
	}
	return nil
}
