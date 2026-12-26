package gateway

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

var errNativeDraft = errors.New("native draft settlement unavailable")

// SettleNativeDraft consumes the edit side of an ordinary admission.
// Only the no-write blocker is publishable without a managed installation.
func (p *SourcePublication) SettleNativeDraft(ctx context.Context, call api.DesignCall, policy CurrentSourcePolicy, records dc.DraftRecords) (*bc.StagedWorkflowResult, bc.UC01DraftWriteDisposition, error) {
	noWrite := bc.UC01DraftWriteDispositionNoAttempt
	if !p.canPrepareDraft(ctx, policy) {
		return nil, noWrite, errNativeDraft
	}
	frozen, err := p.boundDraft(call)
	if err != nil {
		return nil, noWrite, err
	}
	a := p.authority
	run := firstRun{authority: a}
	check := func() first.Check { return first.Policy(run.checkPolicy) }
	if records == nil && a.checkDraftSetup(ctx, policy, check) != nil {
		return nil, noWrite, errNativeDraft
	}
	// Only the protected preparation read is available on this deployment.
	// The ordinary configuration cannot supply inventory or a review listener.
	design := dc.GovernedDesign{Enabled: true, Records: records, Admission: draftAdmission(ctx, a.attempt, a.invocationID)}
	_, review, write, ownerErr := design.SubmitWithDisposition(ctx, copiedAttempt(a.attempt), frozen, check)
	if !errors.Is(ownerErr, designwork.ErrDraftPrerequisiteMissing) || review != nil || write != noWrite || !p.canStageDraft(ctx) {
		return nil, write, errNativeDraft
	}
	reply, effect, _, err := sourcepublication.DraftUnavailable(a.invocationID)
	if err != nil {
		return nil, write, err
	}
	p.authority.draftSettled.Store(&reply)
	return &bc.StagedWorkflowResult{Reply: reply, Effects: []bc.StagedEffect{effect}}, write, nil
}
