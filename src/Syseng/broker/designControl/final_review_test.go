package designcontrol

import (
	"context"
	"errors"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type interruptedFinalStore struct {
	head   designwork.Head
	data   []byte
	writes int
}

func (s *interruptedFinalStore) FinalReview(_ context.Context, _ api.AuthenticatedCaller, _ string, apply func(designwork.Head, []byte) ([]byte, string, bool, error)) error {
	data, _, terminal, err := apply(s.head, s.data)
	if err != nil || data == nil {
		return err
	}
	s.data = data
	s.writes++
	if terminal {
		return errors.New("response lost after settlement")
	}
	return nil
}

func TestFinalReviewLostReply(t *testing.T) {
	ctx := t.Context()
	ledger, plan := completionFixture()
	schedule := bc.UC01DraftStageSchedule{EffectiveOrder: []string{"Design", "Final validation"}, FinalStage: "Final validation"}
	store := &interruptedFinalStore{head: designwork.Head{Ledger: ledger, Version: "current", Read: bc.UC01DraftReadSet{Schedule: &schedule}}}
	caller := api.AuthenticatedCaller{Role: api.CallerRoleEngineer, PrincipalId: "e", ProjectId: "p"}
	observe := func(_ context.Context, r api.UC01RevisionBinding, id string) (owner.UC01AgreedScenario, error) {
		return owner.UC01AgreedScenario{ScenarioId: id, Request: api.SimulationRequest{ScenarioName: "pump"}, ObservedRevision: r, Disposition: bc.UC01ExecutionStateCompleted, ExpectedBehaviourObserved: true}, nil
	}
	p := FinalProviders{Inspect: func(context.Context, []bc.UC01WorkingDraftSource) (owner.UC01FinalValidationPlan, error) {
		return plan, nil
	}, Run: observe, Observe: observe}
	handle := NewFinalReviewHandler(store, p)
	read := api.ReadReviewOffer{StageName: schedule.FinalStage}
	agent := caller
	agent.Role = api.CallerRoleAgent
	if got, err := handle(ctx, agent, read); err != nil || got.FinalOffer != nil || store.writes != 0 {
		t.Fatal("agent read protected evidence")
	}
	offered, err := handle(ctx, caller, read)
	if err != nil || offered.FinalOffer == nil || store.writes != 1 {
		t.Fatal("reservation", offered, err)
	}
	command := api.DecideReviewOffer{OfferId: plan.Validation.AttemptId, DraftId: plan.Assembled.CandidateId, Choice: owner.UC01DecisionApprove, FinalConfirmation: &api.UC01FinalConfirmation{ArchitectureReviewed: true, ExpectedBehaviourConfirmed: true, SimplicityConfirmed: true}}
	mixed := command
	mixed.FeedbackKind = "unresolvedDecision"
	if got, err := handle(ctx, caller, mixed); err != nil || got.Outcome != api.UC01OutcomeRejected || store.writes != 1 {
		t.Fatal("ordinary feedback crossed final review boundary")
	}
	plan.TraceEvidence.NeedsTraceable = false
	if got, err := handle(ctx, caller, command); err != nil || got.Outcome != api.UC01OutcomeRejected || store.writes != 1 {
		t.Fatal("accepted stale trace", got, err)
	}
	plan.TraceEvidence.NeedsTraceable = true
	if got, err := handle(ctx, caller, command); err == nil || got.Outcome == api.UC01OutcomeComplete || store.writes != 2 {
		t.Fatal("ambiguous commit", got, err, store.writes)
	}
	retry := NewFinalReviewHandler(store, FinalProviders{})
	if got, err := retry(ctx, caller, command); err != nil || got.Outcome != api.UC01OutcomeComplete || store.writes != 2 {
		t.Fatal("failed exact recovery", got, err)
	}
}
