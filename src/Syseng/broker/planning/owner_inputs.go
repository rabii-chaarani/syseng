package planning

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// InputBinding supplies private providers and independently verified preflight
// evidence for one dispatch. The generated dispatch and staged channels
// synchronize its lifetime with the gateway's exclusive admission.
type InputBinding struct {
	Context    context.Context
	Proof      bc.PlanningAdmissionProof
	Current    *bc.ProjectRecordsResult
	Revision   RevisionReader
	Resolution RuleReader
	Pin        string
}

type inputKey struct {
	caller  api.AuthenticatedCaller
	request string
}

type Owner struct {
	Binding *InputBinding
	live    map[inputKey]AcceptedInput
}

func (o *Owner) acceptedInput(b *InputBinding, key inputKey) (AcceptedInput, error) {
	current := b.Current
	var zero AcceptedInput
	if current == nil || current.PlanningRead == nil {
		return zero, errors.New("missing planning preflight")
	}
	read := current.PlanningRead
	live, known := o.live[key]
	if current.Planning == nil {
		if known || read.Status != bc.PlanningInputReadStatusVerifiedAbsent {
			return zero, errors.New("conflicting planning state")
		}
		return zero, nil
	}
	if read.EstablishedPin == nil || read.AcceptedStateIdentity == nil || *read.AcceptedStateIdentity != b.Proof.OwnerIdentity {
		return zero, errors.New("unverified planning preflight")
	}
	if known {
		if live.Identity != *read.AcceptedStateIdentity || live.Pin != *read.EstablishedPin {
			return zero, errors.New("changed planning state")
		}
		return live, nil
	}
	recovered := AcceptedInput{Identity: *read.AcceptedStateIdentity, Pin: *read.EstablishedPin}
	switch read.AcceptedPhase {
	case bc.AcceptedPlanningReadPhaseAwaitingCorrection:
		recovered.Pending = pc.CallRouteCorrection
	case bc.AcceptedPlanningReadPhaseAwaitingRules:
		recovered.Pending = pc.CallRouteRuleRetry
	default:
		return zero, errors.New("unavailable planning input phase")
	}
	return recovered, nil
}

func (o *Owner) runInput(ctx context.Context, port bc.WorkflowDispatchPort, d bc.WorkflowDispatch, proof bc.PlanningAdmissionProof) error {
	b := o.Binding
	if b == nil || proof != b.Proof || d.InvocationId != proof.Exchange.InvocationId || d.Caller != proof.Caller {
		return errors.New("planning admission does not match dispatch")
	}
	switch request := d.Request.(type) {
	case api.StartPlanning:
		if b.Current.Planning != nil || proof.OwnerIdentity != proof.RequestIdentity {
			return errors.New("start requires new request")
		}
	case api.ContinuePlanning:
		if b.Current.Planning == nil || request.RequestId != proof.RequestIdentity {
			return errors.New("continuation requires known request")
		}
	default:
		return errors.New("unsupported planning input")
	}
	key := inputKey{d.Caller, proof.RequestIdentity}
	accepted, err := o.acceptedInput(b, key)
	if err != nil {
		return err
	}
	read := InputReaders{Revision: b.Revision, Resolution: b.Resolution, Configuration: func(_ context.Context, query bc.PlanningInputReadKey) (*bc.ProjectRecordsResult, error) {
		if err := sendPlanningChannel(ctx, port.RecordSelection, &bc.RecordSelection{Caller: d.Caller, PlanningRead: &query}); err != nil {
			return nil, err
		}
		return receivePlanningChannel(ctx, port.ProjectRecords)
	}}
	result, err := accepted.Evaluate(b.Context, proof, d.Request, b.Current.Planning, read)
	if err != nil {
		return err
	}
	if result.RequestId != key.request || result.Recipient != key.caller.PrincipalId || result.ReturnedPlan != nil {
		return errors.New("unbound planning response")
	}
	if result.Outcome != "refused" {
		if result.Record == nil {
			return errors.New("missing planning record")
		}
		accepted.Pending = result.Pending
		accepted.Identity, err = bc.PlanningRecordIdentity(d.Caller, &accepted.Pin, *result.Record)
		if err != nil {
			return err
		}
		b.Pin = accepted.Pin
		ack, err := updatePlanningRecord(ctx, port, &bc.ProjectRecordUpdate{Caller: d.Caller, Planning: result.Record})
		if err != nil || ack == nil || !ack.Committed || ack.Blocker != nil {
			return errors.New("planning input not accepted")
		}
		if result.Record.Closed || result.Record.Plan != nil {
			delete(o.live, key)
		} else {
			o.live[key] = accepted
		}
	}
	return stagePlanningReply(ctx, port.Staged, planningReply(result))
}
