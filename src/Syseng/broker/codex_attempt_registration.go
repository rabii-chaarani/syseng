package broker

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (routes *CodexAttemptRoutes) registerObservation(observation codexObservedAttempt) (*codexAttemptSlot, error) {
	routes.mutex.Lock()
	defer routes.mutex.Unlock()
	slot := routes.reserveAttempt(observation.attempt.AttemptId)
	if slot == nil || slot.observation != nil {
		return nil, errors.New("Codex observation is already registered or retired")
	}
	if observation.attempt.RequestFingerprint != nil {
		fingerprint := *observation.attempt.RequestFingerprint
		observation.attempt.RequestFingerprint = &fingerprint
	}
	slot.observation = &observation
	close(slot.observed)
	return slot, nil
}

func (routes *CodexAttemptRoutes) registerDispatch(ctx context.Context, attempt contracts.AgentAttempt) (*codexAttemptSlot, error) {
	routes.mutex.Lock()
	defer routes.mutex.Unlock()
	slot := routes.reserveAttempt(attempt.AttemptId)
	if slot == nil || slot.dispatch {
		return nil, errors.New("Codex dispatch is already registered or retired")
	}
	slot.dispatch = true
	slot.dispatchCtx = ctx
	close(slot.paired)
	return slot, nil
}

func (routes *CodexAttemptRoutes) reserveAttempt(id string) *codexAttemptSlot {
	if slot, exists := routes.slots[id]; exists {
		return slot
	}
	ctx, cancel := context.WithCancel(routes.lifetime)
	slot := &codexAttemptSlot{
		ctx: ctx, cancel: cancel, observed: make(chan struct{}), paired: make(chan struct{}),
		report: make(chan contracts.AttemptReport, 1),
	}
	routes.slots[id] = slot
	return slot
}

func (routes *CodexAttemptRoutes) retireAttempt(id string, slot *codexAttemptSlot) {
	routes.mutex.Lock()
	routes.slots[id] = nil
	routes.mutex.Unlock()
	slot.cancel()
}
