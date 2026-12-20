package broker_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	design "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Both contenders receive the same authenticated value before either
// occurrence starts. Only the winner may reach the authority check.
func raceEarlyClaims(h broker.UnixHandlers, d ports.WorkflowDispatch, o *intentObservation) (*design.EarlySimulationInvocation, error) {
	start := make(chan struct{})
	results := make(chan *design.EarlySimulationInvocation, 2)
	for range 2 {
		go func() {
			<-start
			life, err := h.NewEarlySimulationOccurrence(d, o.downstream())
			if err != nil {
				life = nil
			}
			results <- life
		}()
	}
	close(start)
	first, second := <-results, <-results
	if (first == nil) == (second == nil) {
		return nil, errors.New("expected precisely one successful claim")
	}
	if first != nil {
		return first, nil
	}
	return second, nil
}

func TestConcurrentEarlyClaims(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	lanes := broker.NewConnections()
	var h broker.UnixHandlers
	if err := h.EnableEarlySimulation(earlyEngineer.ProjectId, lanes.SysengBrokerGatewayDesign); err != nil {
		t.Fatal(err)
	}
	profile := &earlyProfile{}
	done := make(chan error, 1)
	go func() {
		select {
		case <-ctx.Done():
			done <- ctx.Err()
		case d := <-lanes.SysengBrokerDesignControlWork.Dispatch:
			done <- exerciseEarlyWinner(ctx, h, lanes.SysengBrokerDesignControlWork, d)
		}
	}()
	runEarlyProfile(t, ctx, h, profile, "")
	if err := <-done; err != nil || profile.checks.Load() != 2 {
		t.Fatal("concurrent intent", err, profile.checks.Load())
	}
}

func exerciseEarlyWinner(ctx context.Context, h broker.UnixHandlers, p ports.WorkflowDispatchPort, d ports.WorkflowDispatch) error {
	var o intentObservation
	target := intentTarget(d)
	life, err := raceEarlyClaims(h, d, &o)
	if err != nil {
		return err
	}
	if _, err = life.Start(ctx); err != nil {
		return err
	}
	state, err := life.SendUC01EarlyTarget(ctx, target)
	if err != nil || state.State != "unavailable" || len(o.selected) != 1 || o.selected[0] != target {
		return errors.New("unexpected winner selection")
	}
	reply := api.EarlySimulationReply{Target: target, Outcome: api.UC01OutcomeUnavailable}
	select {
	case p.Staged <- &ports.StagedWorkflowResult{Reply: reply}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
