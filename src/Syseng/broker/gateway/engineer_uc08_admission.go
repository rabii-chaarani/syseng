package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	modelowner "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type EngineerUC08Admission struct {
	enabled bool
	model   func(context.Context, brokercontracts.ModelEvidencePort) error
}

// NewEngineerUC08AdmissionWithProvider configures the opt-in gateway and its
// trusted ModelAdapter runner. The zero value leaves launch disabled.
func NewEngineerUC08AdmissionWithProvider(enabled bool, model func(context.Context, brokercontracts.ModelEvidencePort) error) *EngineerUC08Admission {
	return &EngineerUC08Admission{enabled: enabled, model: model}
}

func (admission *EngineerUC08Admission) AdmitEngineerScenario(ctx context.Context, payload json.RawMessage) (contracts.ScenarioExerciseReply, error) {
	if admission == nil || !admission.enabled || admission.model == nil {
		return contracts.ScenarioExerciseReply{}, errors.New("UC08 scenario execution is disabled")
	}
	caller, submitted, err := engineeradmission.ConsumeScenario(ctx, payload)
	if err != nil {
		return contracts.ScenarioExerciseReply{}, err
	}
	invocation, err := newEngineerInvocationID()
	if err != nil {
		return contracts.ScenarioExerciseReply{}, err
	}
	request := brokercontracts.ScenarioRequest{
		ModelKey: submitted.ModelKey, ScenarioKey: submitted.ScenarioKey, SuppliedInputs: slices.Clone(submitted.SuppliedInputs),
	}
	run, stop := context.WithCancel(ctx)
	session := openEngineerScenarioSession(run, caller, invocation, request, admission.model)
	defer func() {
		stop()
		<-session.done
	}()
	dispatch := make(chan brokercontracts.WorkflowDispatch, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	dispatch <- brokercontracts.WorkflowDispatch{InvocationId: invocation, Caller: caller, Request: submitted}
	close(dispatch)
	port := brokercontracts.WorkflowDispatchPort{Dispatch: dispatch, Staged: staged}
	if err := modelowner.RunScenarioDispatch(run, port, session); err != nil {
		return contracts.ScenarioExerciseReply{}, err
	}
	if err := ctx.Err(); err != nil {
		return contracts.ScenarioExerciseReply{}, err
	}
	select {
	case result := <-staged:
		if result != nil && len(result.Effects) == 0 {
			if reply, ok := result.Reply.(contracts.ScenarioExerciseReply); ok {
				return reply, nil
			}
		}
	default:
	}
	return contracts.ScenarioExerciseReply{}, errors.New("UC08 owner did not stage a scenario exercise reply")
}
