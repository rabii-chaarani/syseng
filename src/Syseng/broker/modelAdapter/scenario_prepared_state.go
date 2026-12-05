package modeladapter

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (s *scenarioAdapterState) existingPreparation(invocation string, request scenarioPreparationRequest) (contracts.ScenarioPreparation, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	previous, ok := s.preparationsByInvocation[invocation]
	if !ok {
		return contracts.ScenarioPreparation{}, false, nil
	}
	if !reflect.DeepEqual(previous.request, request) {
		return contracts.ScenarioPreparation{}, true, errors.New("scenario preparation does not match the invocation's established exchange")
	}
	return cloneScenarioPreparation(previous.preparation), true, nil
}

func (s *scenarioAdapterState) prepareBinding(invocation string, request scenarioPreparationRequest, binding preparedScenario) (contracts.ScenarioPreparation, error) {
	resolved := binding.scenario
	preparation := contracts.ScenarioPreparation{Outcome: contracts.ScenarioPreparationOutcomeReady, ResolvedScenario: &resolved}
	return s.recordPreparation(invocation, request, preparation, &binding)
}

func (s *scenarioAdapterState) recordPreparation(invocation string, request scenarioPreparationRequest, preparation contracts.ScenarioPreparation, binding *preparedScenario) (contracts.ScenarioPreparation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if previous, ok := s.preparationsByInvocation[invocation]; ok {
		if reflect.DeepEqual(previous.request, request) {
			return cloneScenarioPreparation(previous.preparation), nil
		}
		return contracts.ScenarioPreparation{}, errors.New("scenario preparation does not match the invocation's established exchange")
	}
	if binding != nil {
		identity, err := newPreparedBindingID(s.preparationsByID)
		if err != nil {
			return contracts.ScenarioPreparation{}, fmt.Errorf("create scenario preparation binding: %w", err)
		}
		preparation.PreparedBindingId = &identity
		s.preparationsByID[identity] = *binding
	}
	s.preparationsByInvocation[invocation] = preparedScenarioRecord{request: request, preparation: cloneScenarioPreparation(preparation)}
	return cloneScenarioPreparation(preparation), nil
}
