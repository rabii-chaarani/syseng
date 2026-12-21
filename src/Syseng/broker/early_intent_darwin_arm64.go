package broker

import (
	"context"
	"errors"
	"net"

	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	design "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
)

type earlySimulationGateway = gateway.EngineerEarlySimulation

// Recheck the same connection and deployment resolver, never caller data
// supplied in the request. A missing kernel identity cannot establish intent.
func (h UnixHandlers) bindEarlyPeer(ctx context.Context, conn *net.UnixConn, resolve unixPeerResolver) context.Context {
	if h.earlySimulation == nil {
		return ctx
	}
	pid, uid, err := nativeSourcePeer(conn)
	if err != nil {
		return ctx
	}
	return engineeradmission.WithEarlyPeer(ctx, func(live context.Context, expected contracts.AuthenticatedCaller) bool {
		current, user, err := nativeSourcePeer(conn)
		if err != nil || current != pid || user != uid {
			return false
		}
		caller, err := resolve(live, conn)
		return err == nil && caller == expected
	})
}

// NewEarlySimulationOccurrence binds the current protected dispatch once.
// The remaining workflow providers belong to the trusted owner composition.
func (h UnixHandlers) NewEarlySimulationOccurrence(dispatch ports.WorkflowDispatch, downstream modelruntime.Providers) (*design.EarlySimulationInvocation, error) {
	if h.earlySimulation == nil {
		return nil, errors.New("early simulation is disabled")
	}
	intent, err := h.earlySimulation.ClaimEarlyIntent(dispatch)
	if err != nil {
		return nil, err
	}
	return design.NewAuthenticatedEarlySimulationWithProviders(intent, downstream)
}

// NewEarlySimulationOccurrenceWithSource binds the generated Design Control
// workflow to its current-scenario read and the typed Operation Gateway lane.
func (h UnixHandlers) NewEarlySimulationOccurrenceWithSource(dispatch ports.WorkflowDispatch, source design.EarlySimulationProviderSource) (*design.EarlySimulationInvocation, error) {
	if h.earlySimulation == nil {
		return nil, errors.New("early simulation is disabled")
	}
	intent, err := h.earlySimulation.ClaimEarlyIntent(dispatch)
	if err != nil {
		return nil, err
	}
	return design.NewAuthenticatedEarlySimulation(intent, source)
}
