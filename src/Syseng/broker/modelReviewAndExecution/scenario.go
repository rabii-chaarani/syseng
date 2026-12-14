package modelreviewandexecution

import (
	"context"
	"errors"
	"fmt"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	reviewcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// ScenarioEvidence provides the preparation and execution for one admitted invocation.
type ScenarioEvidence interface {
	Prepare(context.Context, brokercontracts.ScenarioRequest) (brokercontracts.ScenarioPreparation, error)
	Execute(ctx context.Context, request brokercontracts.ScenarioRequest, bindingID string) (brokercontracts.ModelEvidenceResult, error)
}

// RunAdmittedScenario runs the UC08 workflow with the invocation's scoped evidence session.
func RunAdmittedScenario(ctx context.Context, request brokercontracts.ScenarioRequest, session ScenarioEvidence) (ExerciseScenarioWorkflowOutput, []modelruntime.Step, error) {
	reply, trace, err := runAdmittedScenario(ctx, request, session)
	return ExerciseScenarioWorkflowOutput{Reason: reply.Reason, Observations: reply.Observations}, trace, err
}

func runAdmittedScenario(ctx context.Context, request brokercontracts.ScenarioRequest, session ScenarioEvidence) (sysengcontracts.ScenarioExerciseReply, []modelruntime.Step, error) {
	if ctx == nil || session == nil {
		return sysengcontracts.ScenarioExerciseReply{}, nil, errors.New("scenario invocation requires a context and an evidence session")
	}
	submitted, err := modelvalue.FromGo(request)
	if err != nil {
		return sysengcontracts.ScenarioExerciseReply{}, nil, err
	}
	invocation, err := NewScenarioExerciseInvocation(modelvalue.Slots{"submitted": submitted}, scenarioProviders(session))
	if err != nil {
		return sysengcontracts.ScenarioExerciseReply{}, nil, err
	}
	snapshot, err := invocation.Start(ctx)
	if err != nil {
		return sysengcontracts.ScenarioExerciseReply{}, snapshot.Trace, err
	}
	outcome := sysengcontracts.ScenarioOutcome(snapshot.State)
	switch outcome {
	case sysengcontracts.ScenarioOutcomeBlockedBeforeStart, sysengcontracts.ScenarioOutcomeCompleted, sysengcontracts.ScenarioOutcomeInterrupted:
	default:
		return sysengcontracts.ScenarioExerciseReply{}, snapshot.Trace, fmt.Errorf("scenario invocation did not reach a terminal state: %q", snapshot.State)
	}
	retained, err := modelvalue.ToGo[*reviewcontracts.ExerciseResult](snapshot.Slots["reply"], nil)
	if err != nil {
		return sysengcontracts.ScenarioExerciseReply{}, snapshot.Trace, err
	}
	if retained == nil {
		return sysengcontracts.ScenarioExerciseReply{}, snapshot.Trace, errors.New("scenario invocation has no retained reply")
	}
	return sysengcontracts.ScenarioExerciseReply{Outcome: outcome, Reason: retained.Reason, Observations: retained.Observations}, snapshot.Trace, nil
}

func scenarioProviders(session ScenarioEvidence) modelruntime.Providers {
	var preparation brokercontracts.ScenarioPreparation
	providers := make(modelruntime.Providers, 5)
	bind := func(name string, provider modelruntime.Provider) { providers[name] = provider }

	bind(BindSysengUC08WorkflowExerciseScenarioWorkflowReadModelProvider(
		func(ctx context.Context, input SysengUC08WorkflowExerciseScenarioWorkflowReadModelProviderInput) (SysengUC08WorkflowExerciseScenarioWorkflowReadModelProviderOutput, error) {
			var output SysengUC08WorkflowExerciseScenarioWorkflowReadModelProviderOutput
			result, err := session.Prepare(ctx, input.Selection)
			if err != nil {
				return output, err
			}
			if err := validateScenarioPreparation(result); err != nil {
				return output, err
			}
			preparation = result
			if result.Outcome == brokercontracts.ScenarioPreparationOutcomeUnreadableModel {
				output.Blocker = result.Reason
			}
			return output, nil
		}))

	bind(BindSysengUC08WorkflowExerciseScenarioWorkflowResolveSelectionProvider(
		func(_ context.Context, _ SysengUC08WorkflowExerciseScenarioWorkflowResolveSelectionProviderInput) (SysengUC08WorkflowExerciseScenarioWorkflowResolveSelectionProviderOutput, error) {
			output := SysengUC08WorkflowExerciseScenarioWorkflowResolveSelectionProviderOutput{ResolvedScenario: preparation.ResolvedScenario}
			if preparation.Outcome == brokercontracts.ScenarioPreparationOutcomeUnresolvedScenario {
				output.Blocker = preparation.Reason
			}
			return output, nil
		}))

	bind(BindSysengUC08WorkflowExerciseScenarioWorkflowCheckInputsProvider(
		func(_ context.Context, _ SysengUC08WorkflowExerciseScenarioWorkflowCheckInputsProviderInput) (SysengUC08WorkflowExerciseScenarioWorkflowCheckInputsProviderOutput, error) {
			var output SysengUC08WorkflowExerciseScenarioWorkflowCheckInputsProviderOutput
			if preparation.Outcome == brokercontracts.ScenarioPreparationOutcomeMissingInput {
				output.Blocker = preparation.Reason
			}
			return output, nil
		}))

	bind(BindSysengUC08WorkflowExerciseScenarioWorkflowCheckStartBehaviourProvider(
		func(_ context.Context, _ SysengUC08WorkflowExerciseScenarioWorkflowCheckStartBehaviourProviderInput) (SysengUC08WorkflowExerciseScenarioWorkflowCheckStartBehaviourProviderOutput, error) {
			var output SysengUC08WorkflowExerciseScenarioWorkflowCheckStartBehaviourProviderOutput
			if preparation.Outcome == brokercontracts.ScenarioPreparationOutcomeMissingStartBehaviour {
				output.Blocker = preparation.Reason
			}
			return output, nil
		}))

	bind(BindSysengUC08WorkflowExerciseScenarioWorkflowRunScenarioProvider(
		func(ctx context.Context, input SysengUC08WorkflowExerciseScenarioWorkflowRunScenarioProviderInput) (SysengUC08WorkflowExerciseScenarioWorkflowRunScenarioProviderOutput, error) {
			var output SysengUC08WorkflowExerciseScenarioWorkflowRunScenarioProviderOutput
			if preparation.Outcome != brokercontracts.ScenarioPreparationOutcomeReady || input.Scenario != *preparation.ResolvedScenario {
				return output, errors.New("scenario execution does not match the prepared scenario")
			}
			result, err := session.Execute(ctx, input.Selection, *preparation.PreparedBindingId)
			if err != nil {
				return output, err
			}
			return projectScenarioTerminal(result)
		}))

	return providers
}

func validateScenarioPreparation(result brokercontracts.ScenarioPreparation) error {
	hasText := func(value *string) bool { return value != nil && strings.TrimSpace(*value) != "" }
	switch result.Outcome {
	case brokercontracts.ScenarioPreparationOutcomeReady:
		if result.Reason == nil && hasText(result.ResolvedScenario) && hasText(result.PreparedBindingId) {
			return nil
		}
	case brokercontracts.ScenarioPreparationOutcomeUnreadableModel, brokercontracts.ScenarioPreparationOutcomeUnresolvedScenario:
		if hasText(result.Reason) && result.ResolvedScenario == nil && result.PreparedBindingId == nil {
			return nil
		}
	case brokercontracts.ScenarioPreparationOutcomeMissingInput, brokercontracts.ScenarioPreparationOutcomeMissingStartBehaviour:
		if hasText(result.Reason) && hasText(result.ResolvedScenario) && result.PreparedBindingId == nil {
			return nil
		}
	}
	return fmt.Errorf("invalid scenario preparation evidence for outcome %q", result.Outcome)
}

func projectScenarioTerminal(result brokercontracts.ModelEvidenceResult) (SysengUC08WorkflowExerciseScenarioWorkflowRunScenarioProviderOutput, error) {
	hasBlocker := result.Blocker != nil && strings.TrimSpace(*result.Blocker) != ""
	switch result.ScenarioExecutionStatus {
	case brokercontracts.ScenarioExecutionStatusNotStarted:
		if hasBlocker && result.Observations == nil {
			return SysengUC08WorkflowExerciseScenarioWorkflowRunScenarioProviderOutput{StopCause: result.Blocker}, nil
		}
	case brokercontracts.ScenarioExecutionStatusCompleted:
		if result.Blocker == nil && result.Observations != nil {
			return SysengUC08WorkflowExerciseScenarioWorkflowRunScenarioProviderOutput{Observed: result.Observations}, nil
		}
	case brokercontracts.ScenarioExecutionStatusInterrupted:
		if hasBlocker && result.Observations != nil {
			return SysengUC08WorkflowExerciseScenarioWorkflowRunScenarioProviderOutput{StopCause: result.Blocker, Observed: result.Observations}, nil
		}
	}
	return SysengUC08WorkflowExerciseScenarioWorkflowRunScenarioProviderOutput{}, fmt.Errorf("invalid scenario execution evidence for status %q", result.ScenarioExecutionStatus)
}
