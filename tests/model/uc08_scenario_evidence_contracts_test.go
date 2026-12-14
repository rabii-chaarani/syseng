package optionalpins

import (
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC08ScenarioEvidenceContracts(t *testing.T) {
	t.Helper()

	var resolution brokercontracts.ScenarioModelResolutionCall
	_ = resolution.Exchange.InvocationId
	_ = resolution.Caller.ProjectId
	_ = resolution.ModelKey

	var port brokercontracts.ModelEvidencePort
	var _ <-chan *brokercontracts.ScenarioModelResolutionCall = port.ResolveExerciseModel

	var preparation brokercontracts.ScenarioPreparation
	var _ brokercontracts.ScenarioPreparationOutcome = preparation.Outcome
	_ = preparation.Reason
	_ = preparation.ResolvedScenario
	_ = preparation.PreparedBindingId
	_ = brokercontracts.ScenarioPreparationOutcomeReady
	_ = brokercontracts.ScenarioPreparationOutcomeUnreadableModel
	_ = brokercontracts.ScenarioPreparationOutcomeUnresolvedScenario
	_ = brokercontracts.ScenarioPreparationOutcomeMissingInput
	_ = brokercontracts.ScenarioPreparationOutcomeMissingStartBehaviour

	var call brokercontracts.ModelEvidenceCall
	_ = call.PreparedBindingId
	var _ brokercontracts.ModelEvidenceOperation = brokercontracts.ModelEvidenceOperationPrepareExercise

	var result brokercontracts.ModelEvidenceResult
	var _ *brokercontracts.ScenarioPreparation = result.ScenarioPreparation
	var _ brokercontracts.ScenarioExecutionStatus = result.ScenarioExecutionStatus
	_ = brokercontracts.ScenarioExecutionStatusNotStarted
	_ = brokercontracts.ScenarioExecutionStatusCompleted
	_ = brokercontracts.ScenarioExecutionStatusInterrupted
	_ = brokercontracts.ScenarioExecutionStatusUnestablished

	var request brokercontracts.ScenarioRequest
	_ = request.ModelKey
	_ = request.ScenarioKey
	_ = request.SuppliedInputs
	var exercise contracts.ExerciseScenario
	_ = exercise.ModelKey
	_ = exercise.ScenarioKey
	_ = exercise.SuppliedInputs
	var reply contracts.ScenarioExerciseReply
	var _ contracts.ScenarioOutcome = reply.Outcome
	_ = reply.Reason
	_ = reply.Observations
}
