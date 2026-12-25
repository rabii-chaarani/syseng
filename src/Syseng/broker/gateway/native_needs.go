package gateway

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// SubmitInitialNeeds holds the inspected installation generation through both
// effects. A failed publication never changes the observed edit disposition.
func (p *SourcePublication) SubmitInitialNeeds(ctx context.Context, m *ManagedFirstUse, call api.DesignCall, design dc.GovernedDesign,
	install func(dc.ReviewTransaction, owner.UC01StageReview) (api.DesignReply, error), publish func(*bc.StagedWorkflowResult) error) (bc.UC01DraftWriteDisposition, error) {
	write := bc.UC01DraftWriteDispositionNoAttempt
	if p == nil || p.authority == nil || !m.configured() || install == nil || publish == nil || design.Open == nil || design.Records == nil || ctx == nil || !p.canStageDraft(ctx) {
		return write, errNativeDraft
	}
	reader, ok := m.Records.(currentHeadReader)
	frozen, err := p.boundDraft(call)
	if !ok || err != nil || frozen.Draft.StageName != "Needs" {
		return write, errNativeDraft
	}
	a := p.authority
	run := firstRun{ManagedFirstUse: m, authority: a, interview: owner.FirstNeedsOrderObservations{
		Exchange: freshFirstExchange(a.invocationID), Caller: a.attempt.Caller,
		AdmittedAttemptId: a.attempt.AttemptId, InterviewFingerprint: *a.attempt.RequestFingerprint,
	}}
	err = run.withInitialHead(ctx, reader, func(h *bc.ProjectRecordsResult) error {
		if !run.bindInitialDraft(ctx, h, &design) {
			return errNativeDraft
		}
		stage, tx, observed, err := design.SubmitWithDisposition(ctx, copiedAttempt(a.attempt), frozen, func() first.Check { return first.Policy(run.checkPolicy) })
		write = observed
		if err != nil || write != bc.UC01DraftWriteDispositionCommitted {
			return errNativeDraft
		}
		reply, err := install(tx, stage)
		if err != nil || reply.Outcome != stage.Outcome || !p.canStageDraft(ctx) {
			return errNativeDraft
		}
		return p.publishNeeds(reply, publish)
	})
	return write, err
}

func (r *firstRun) bindInitialDraft(ctx context.Context, h *bc.ProjectRecordsResult, design *dc.GovernedDesign) bool {
	a := r.authority
	if h.DraftReadSet == nil || h.DraftReadSet.FirstNeedsLineage == nil || h.DesignVersion == nil || h.DraftReadSet.CurrentStage != "Needs" || len(h.DraftReadSet.ApprovedInputs) != 0 {
		return false
	}
	design.Admission = draftAdmission(ctx, a.attempt, a.invocationID)
	forward := design.Admission.Forward
	design.Admission.Forward = func(e bc.StagedEffect, u bc.ProjectRecordUpdate) (*bc.UC01DraftWriteKey, error) {
		c := u.WorkingDraftSourceCommit
		if c == nil || c.ExpectedPrevious != nil || c.ExpectedDesignVersion != *h.DesignVersion || c.Source.Base != h.DraftReadSet.Base || len(c.Source.ObservedInputs) != 0 {
			return nil, errNativeDraft
		}
		return forward(e, u)
	}
	return true
}

func (p *SourcePublication) publishNeeds(reply api.DesignReply, publish func(*bc.StagedWorkflowResult) error) error {
	a := p.authority

	effect, _, err := sourcepublication.ForManagedDraft(a.invocationID, reply)
	if err != nil {
		return err
	}
	a.draftSettled.Store(&reply)
	return publish(&bc.StagedWorkflowResult{Reply: reply, Effects: []bc.StagedEffect{effect}})
}
