package broker_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	design "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	rt "github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	mv "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type intentObservation struct {
	late     *design.EarlySimulationInvocation
	selected []ports.UC01EarlyTarget
	state    string
	dispatch ports.WorkflowDispatch
	err      error
}

// The controlled selector stops at the first downstream boundary. Nothing in
// this fixture supplies intent, authorizes a launch, or simulates a start.
func (o *intentObservation) downstream() rt.Providers {
	selectSite, selector := design.BindSysengUC01EarlySimulationRunRequestedEarlySimulationSelectScenarioProvider(
		func(_ context.Context, in design.SysengUC01EarlySimulationRunRequestedEarlySimulationSelectScenarioProviderInput) (design.SysengUC01EarlySimulationRunRequestedEarlySimulationSelectScenarioProviderOutput, error) {
			o.selected = append(o.selected, in.Target)
			return design.SysengUC01EarlySimulationRunRequestedEarlySimulationSelectScenarioProviderOutput{}, nil
		})
	admit, _ := design.BindSysengUC01EarlySimulationRunRequestedEarlySimulationAdmitExecutionProvider(nil)
	launch, _ := design.BindSysengUC01EarlySimulationRunRequestedEarlySimulationLaunchScenarioProvider(nil)
	terminal, _ := design.BindSysengUC01EarlySimulationRunRequestedEarlySimulationObserveTerminalProvider(nil)
	forbidden := func(context.Context, mv.Slots) (mv.Slots, error) { return nil, errors.New("unexpected execution") }
	return rt.Providers{selectSite: selector, admit: forbidden, launch: forbidden, terminal: forbidden}
}

func intentTarget(d ports.WorkflowDispatch) ports.UC01EarlyTarget {
	request := d.Request.(api.RequestEarlySimulation)
	return ports.UC01EarlyTarget{AttemptId: d.InvocationId, Revision: request.Revision, ScenarioId: request.ScenarioId}
}

func changeIntent(d ports.WorkflowDispatch, variant string) ports.WorkflowDispatch {
	req := d.Request.(api.RequestEarlySimulation)
	switch variant {
	case "stage":
		req.Revision.StageName = "other"
	case "revision":
		req.Revision.RevisionKey = "stale"
	case "fingerprint":
		req.Revision.Fingerprint = "other"
	case "scenario":
		req.ScenarioId = "UC01ProbeDecoy::Quick"
	case "invocation":
		d.InvocationId = "foreign"
	case "principal":
		d.Caller.PrincipalId = "other"
	case "project":
		d.Caller.ProjectId = "other"
	case "role":
		d.Caller.Role = api.CallerRoleAgent
	case "operation":
		d.Request = api.GenerateSource{}
		return d
	}
	d.Request = req
	return d
}

func (o *intentObservation) evaluate(ctx context.Context, h broker.UnixHandlers, profile *earlyProfile, variant string) (api.EarlySimulationReply, error) {
	d := o.dispatch
	target := intentTarget(d)
	reply := api.EarlySimulationReply{Target: target, Outcome: api.UC01OutcomeRejected}
	life, err := h.NewEarlySimulationOccurrence(changeIntent(d, variant), o.downstream())
	if variant != "valid" && variant != "revoked" && variant != "canceled" && variant != "retired" {
		if err == nil || life != nil {
			return reply, errors.New("altered dispatch obtained an occurrence")
		}
		return reply, nil
	}
	if err != nil {
		return reply, err
	}
	if _, err = life.Start(ctx); err != nil {
		return reply, err
	}
	if variant == "revoked" {
		profile.revoked.Store(true)
	}
	if variant == "canceled" {
		stopped, cancel := context.WithCancel(ctx)
		cancel()
		if _, err = life.SendUC01EarlyTarget(stopped, target); !errors.Is(err, context.Canceled) {
			return reply, fmt.Errorf("cancellation: %v", err)
		}
		return reply, nil
	}
	if variant == "retired" {
		// Return a controlled unavailable reply first and attempt observation only
		// after the protected handler and client have both exited.
		o.late = life
		reply.Outcome = api.UC01OutcomeUnavailable
		return reply, nil
	}
	state, err := life.SendUC01EarlyTarget(ctx, target)
	if err != nil {
		return reply, err
	}
	o.state = state.State
	reply.Outcome, err = mv.ToGo[api.UC01Outcome](state.Slots["outcome"], nil)
	if err != nil {
		return reply, err
	}
	reply.Reason, err = mv.ToGo[string](state.Slots["reason"], nil)
	if err != nil {
		return reply, err
	}
	if again, err := h.NewEarlySimulationOccurrence(d, o.downstream()); err == nil || again != nil {
		return reply, errors.New("replay obtained fresh authority")
	}
	return reply, nil
}

func driveIntent(t *testing.T, variant string) (intentObservation, api.EarlySimulationReply, int32) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	lanes := broker.NewConnections()
	var h broker.UnixHandlers
	if err := h.EnableEarlySimulation(earlyEngineer.ProjectId, lanes.SysengBrokerGatewayDesign); err != nil {
		t.Fatal(err)
	}
	profile := &earlyProfile{}
	completed := make(chan intentObservation, 1)
	go func() {
		var o intentObservation
		select {
		case <-ctx.Done():
			return
		case o.dispatch = <-lanes.SysengBrokerDesignControlWork.Dispatch:
		}
		reply, err := o.evaluate(ctx, h, profile, variant)
		o.err = err
		select {
		case <-ctx.Done():
			return
		case lanes.SysengBrokerDesignControlWork.Staged <- &ports.StagedWorkflowResult{Reply: reply}:
		}
		completed <- o
	}()
	reply := runEarlyProfile(t, ctx, h, profile, "")
	o := <-completed
	if o.err != nil || o.dispatch.Caller != earlyEngineer || o.dispatch.Request != uc01IngressRequest || reply.Target != intentTarget(o.dispatch) || reply.Started != nil || reply.EarlyEvidence != nil {
		t.Fatalf("bad occurrence %+v %+v", o, reply)
	}
	if o.late != nil {
		state, err := o.late.SendUC01EarlyTarget(ctx, reply.Target)
		if err != nil || state.State != "startRefused" {
			t.Fatalf("retired occurrence: %s %v", state.State, err)
		}
	}
	return o, reply, profile.checks.Load()
}

func TestEarlyIntentCurrent(t *testing.T) {
	o, reply, checks := driveIntent(t, "valid")
	if checks != 2 || o.state != "unavailable" || reply.Outcome != api.UC01OutcomeUnavailable || len(o.selected) != 1 || o.selected[0] != reply.Target {
		t.Fatalf("want exact authorized intent, one selection and no launch: %+v %+v", o, reply)
	}
}

func TestEarlyIntentRefusals(t *testing.T) {
	for _, variant := range []string{"revoked", "retired", "canceled", "stage", "revision", "fingerprint", "scenario", "invocation", "principal", "project", "role", "operation"} {
		t.Run(variant, func(t *testing.T) {
			o, reply, checks := driveIntent(t, variant)
			if len(o.selected) != 0 {
				t.Fatalf("unexpected selection: %+v", o.selected)
			}
			if variant == "revoked" && (checks != 2 || o.state != "startRefused" || reply.Outcome != api.UC01OutcomeRejected || reply.Reason != "explicit authorized engineer intent for this attempt is required") {
				t.Fatalf("revoked intent: %+v %+v", o, reply)
			}
		})
	}
}
