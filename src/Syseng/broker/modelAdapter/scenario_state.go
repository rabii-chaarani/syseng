package modeladapter

import (
	"sync"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/contractbase"
)

type scenarioAdapterState struct {
	mu                       sync.Mutex
	selections               map[string]resolvedScenarioModel
	preparationsByInvocation map[string]preparedScenarioRecord
	preparationsByID         map[string]preparedScenario
	executionsByBinding      map[string]scenarioExecutionReceipt
}

type resolvedScenarioModel struct {
	exchange   contracts.EvidenceExchange
	caller     contractbase.AuthenticatedCaller
	scope      contracts.EvidenceScope
	modelKey   string
	modelEntry string
}

type scenarioPreparationRequest struct {
	exchange   contracts.EvidenceExchange
	scope      contracts.EvidenceScope
	modelEntry string
	scenario   contracts.ScenarioRequest
}

type preparedScenarioRecord struct {
	request     scenarioPreparationRequest
	preparation contracts.ScenarioPreparation
}

type preparedScenario struct {
	exchange   contracts.EvidenceExchange
	caller     contractbase.AuthenticatedCaller
	scope      contracts.EvidenceScope
	modelKey   string
	modelEntry string
	scenario   string
	inputs     []preparedScenarioInput
	sources    []byte
}

func newScenarioAdapterState() *scenarioAdapterState {
	return &scenarioAdapterState{
		selections:               make(map[string]resolvedScenarioModel),
		preparationsByInvocation: make(map[string]preparedScenarioRecord),
		preparationsByID:         make(map[string]preparedScenario),
	}
}

func (a *Adapter) scenarioState() *scenarioAdapterState {
	if a.scenarios == nil {
		a.scenarios = newScenarioAdapterState()
	}
	return a.scenarios
}
