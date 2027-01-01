package designcontrol

import (
	"context"
	"encoding/json"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (f *StandaloneFinal) final(ctx context.Context, h designwork.Head, a owner.UC01Assembly, files []bc.SourceFile, final api.DecisionRoute) (string, error) {
	c := f.Current
	if !identified(c.Attempt) {
		return "", errStandalone
	}
	providers := f.finalProviders(&c, a, files)
	state, err := f.presentation(ctx, h, &c, providers)
	if err != nil {
		return "", err
	}
	if _, ok := state.recheck(ctx, h, providers, nil); !ok || !f.currentObservations() {
		return "", errStandalone
	}
	if c.PolicyRevision != "" {
		c.FinalOrigin = final
	}
	if final == api.DecisionRouteAutomatic {
		c.Phase = "complete"
		return c.Phase, f.advance(c)
	}
	choice, err := f.finalChoice(ctx, files, state, c)
	if err != nil {
		return "", err
	}
	if choice == "" {
		return "presented", nil
	}
	return f.settleFinal(ctx, h, providers, state, c, choice)
}

func (f *StandaloneFinal) settleFinal(ctx context.Context, h designwork.Head, providers FinalProviders, state finalPresentation, c st.Checkpoint, choice string) (string, error) {
	decision := api.DecideReviewOffer{OfferId: c.Attempt, DraftId: state.Offer.Assembly.CandidateId, Choice: owner.UC01DecisionWithhold}
	c.Phase = "withheld"
	if choice == "confirmed" {
		decision.Choice = owner.UC01DecisionApprove
		decision.FinalConfirmation = &api.UC01FinalConfirmation{ArchitectureReviewed: true, ExpectedBehaviourConfirmed: true, SimplicityConfirmed: true}
		c.Phase = "complete"
	} else if choice != "withheld" {
		return "", errStandalone
	}
	if !state.settle(ctx, h, providers, decision) {
		return "", errStandalone
	}
	var err error
	c.Presentation, err = json.Marshal(state)
	if err != nil {
		return "", err
	}
	return c.Phase, f.advance(c)
}

func (f *StandaloneFinal) presentation(ctx context.Context, h designwork.Head, c *st.Checkpoint, providers FinalProviders) (finalPresentation, error) {
	var state finalPresentation
	if c.Phase != "running" {
		if c.Phase != "presented" || json.Unmarshal(c.Presentation, &state) != nil || state.Version != h.Version || state.Reviewer != f.Reviewer || state.Decision != nil {
			return state, errStandalone
		}
		return state, nil
	}
	state, err := prepareFinal(ctx, h, f.Reviewer, providers)
	if err != nil {
		return state, err
	}
	if !c.Matches(f.Qualification.Scenarios) || ctx.Err() != nil {
		return state, errStandalone
	}
	c.Phase = "presented"
	c.Presentation, err = json.Marshal(state)
	if err != nil {
		return state, err
	}
	return state, f.advance(*c)
}

func (f *StandaloneFinal) finalChoice(ctx context.Context, files []bc.SourceFile, state finalPresentation, c st.Checkpoint) (string, error) {
	if f.Prompt == nil {
		return "", nil
	}
	evidence, err := json.MarshalIndent(state.Offer, "", "  ")
	if err != nil {
		return "", err
	}
	outcomes, _ := json.MarshalIndent(c.Outcomes, "", "  ")
	choice, err := f.Prompt(ctx, f.Reviewer.ProjectId, "Final validation", state.Version, state.Offer.Assembly.Revision.Fingerprint, append([]bc.SourceFile{{Path: "Observed results", Contents: string(outcomes)}, {Path: "Final evidence", Contents: string(evidence)}}, files...))
	if err != nil || ctx.Err() != nil {
		return "", errStandalone
	}
	return choice, nil
}
