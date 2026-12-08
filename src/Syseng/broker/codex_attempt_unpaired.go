package broker

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (routes *CodexAttemptRoutes) retireUnpairedAttempt(id string, slot *codexAttemptSlot) bool {
	routes.mutex.Lock()
	if routes.slots[id] != slot || slot.dispatch {
		routes.mutex.Unlock()
		return false
	}
	routes.slots[id] = nil
	routes.mutex.Unlock()
	slot.cancel()
	return true
}

func (routes *CodexAttemptRoutes) reportUnpairedObservation(parent context.Context, host contracts.HostObservationPort, observed contracts.AgentAttempt, written *codexObservationWrite) error {
	ctx, cancel := context.WithTimeout(parent, routes.observationPairTimeout)
	defer cancel()
	report, err := routes.readCodexAttemptReport(ctx, observed, contracts.AgentDispatch{})
	if err != nil {
		return err
	}
	written.deadline, _ = ctx.Deadline()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case host.Report <- report:
		return nil
	}
}
