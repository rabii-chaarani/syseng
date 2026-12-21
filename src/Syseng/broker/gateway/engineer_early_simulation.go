package gateway

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type EngineerEarlySimulation struct {
	project string
	design  brokercontracts.WorkflowDispatchPortPeer
	active  chan struct{}
	intent  atomic.Pointer[engineeradmission.EarlyIntent]
	pending *brokercontracts.UC01EarlyTarget
}

func NewEngineerEarlySimulation(project string, design brokercontracts.WorkflowDispatchPortPeer) (*EngineerEarlySimulation, error) {
	if strings.TrimSpace(project) == "" || design.Dispatch == nil || design.Staged == nil {
		return nil, errors.New("early simulation requires a project and a complete Design Control port")
	}
	return &EngineerEarlySimulation{project: project, design: design, active: make(chan struct{}, 1)}, nil
}

func (admission *EngineerEarlySimulation) Dispatch(ctx context.Context, payload []byte) (contracts.EarlySimulationReply, error) {
	if ctx == nil {
		return contracts.EarlySimulationReply{}, errors.New("early simulation requires a verified request context")
	}
	ctx, retire := context.WithCancel(ctx)
	defer retire()
	intent, err := engineeradmission.ConsumeEarlySimulation(ctx, payload, admission.project, newEngineerInvocationID)
	if err != nil {
		return contracts.EarlySimulationReply{}, err
	}
	select {
	case <-ctx.Done():
		return contracts.EarlySimulationReply{}, ctx.Err()
	case admission.active <- struct{}{}:
	}
	defer func() { <-admission.active }()
	if admission.pending != nil {
		// The serial owner must finish its previous staged send before it can receive a new dispatch.
		if _, err := admission.awaitReply(ctx); err != nil && ctx.Err() != nil {
			return contracts.EarlySimulationReply{}, err
		}
	}

	admission.intent.Store(intent)
	defer func() {
		retire()
		admission.intent.Store(nil)
	}()
	if err := sendEarlySimulation(ctx, admission.design.Dispatch, intent.Dispatch()); err != nil {
		return contracts.EarlySimulationReply{}, err
	}
	target := intent.Target()
	admission.pending = &target
	return admission.awaitReply(ctx)
}

func sendEarlySimulation(ctx context.Context, port chan<- brokercontracts.WorkflowDispatch, dispatch brokercontracts.WorkflowDispatch) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	defer func() {
		if recover() != nil {
			err = errors.New("Design Control dispatch port is closed")
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case port <- dispatch:
		return nil
	}
}

func (admission *EngineerEarlySimulation) awaitReply(ctx context.Context) (contracts.EarlySimulationReply, error) {
	expected := *admission.pending
	for {
		select {
		case <-ctx.Done():
			return contracts.EarlySimulationReply{}, ctx.Err()
		case result, ok := <-admission.design.Staged:
			if !ok || result == nil {
				admission.pending = nil
				return contracts.EarlySimulationReply{}, errors.New("Design Control returned no early simulation reply")
			}
			reply, ok := result.Reply.(contracts.EarlySimulationReply)
			if !ok {
				admission.pending = nil
				return contracts.EarlySimulationReply{}, errors.New("Design Control returned an invalid early simulation reply")
			}
			// A canceled invocation can leave a late response on the shared channel.
			if reply.Target.AttemptId != expected.AttemptId {
				continue
			}
			admission.pending = nil
			if !correlatedEarlySimulationReply(reply, expected) || len(result.Effects) != 0 {
				return contracts.EarlySimulationReply{}, errors.New("Design Control returned uncorrelated or unapproved early simulation data")
			}
			if err := ctx.Err(); err != nil {
				return contracts.EarlySimulationReply{}, err
			}
			return reply, nil
		}
	}
}

func correlatedEarlySimulationReply(reply contracts.EarlySimulationReply, expected brokercontracts.UC01EarlyTarget) bool {
	if reply.Target != expected {
		return false
	}
	if reply.Started == nil {
		return reply.EarlyEvidence == nil
	}
	if reply.Started.Target != expected || strings.TrimSpace(reply.Started.RunId) == "" {
		return false
	}
	if reply.EarlyEvidence == nil {
		return true
	}
	return reply.EarlyEvidence.Scenario.ScenarioId == expected.ScenarioId &&
		reply.EarlyEvidence.Scenario.ObservedRevision == expected.Revision
}
