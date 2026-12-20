package modelreviewandexecution

import (
	"context"
	"errors"
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ScenarioDispatchEvidence binds the provider session to one gateway admission.
type ScenarioDispatchEvidence interface {
	ScenarioEvidence
	MatchesInvocation(sysengcontracts.AuthenticatedCaller, string) bool
}

// RunScenarioDispatch handles one admitted UC08 invocation and stages its retained terminal reply.
func RunScenarioDispatch(ctx context.Context, port brokercontracts.WorkflowDispatchPort, session ScenarioDispatchEvidence) error {
	if ctx == nil || port.Dispatch == nil || port.Staged == nil {
		return errors.New("UC08 workflow dispatch requires a context and a complete port")
	}
	var dispatch brokercontracts.WorkflowDispatch
	select {
	case <-ctx.Done():
		return ctx.Err()
	case received, ok := <-port.Dispatch:
		if !ok {
			return errors.New("UC08 workflow dispatch input is closed")
		}
		dispatch = received
	}
	if dispatch.Caller.Role != sysengcontracts.CallerRoleEngineer || dispatch.InvocationId == "" ||
		dispatch.Attempt != nil || session == nil || !session.MatchesInvocation(dispatch.Caller, dispatch.InvocationId) {
		return errors.New("UC08 workflow dispatch requires an admitted engineer invocation")
	}

	request, ok := dispatch.Request.(sysengcontracts.ExerciseScenario)
	if !ok {
		pointer, ok := dispatch.Request.(*sysengcontracts.ExerciseScenario)
		if !ok || pointer == nil {
			return fmt.Errorf("UC08 workflow dispatch request is %T", dispatch.Request)
		}
		request = *pointer
	}
	reply, _, err := runAdmittedScenario(ctx, brokercontracts.ScenarioRequest{
		ModelKey: request.ModelKey, ScenarioKey: request.ScenarioKey, SuppliedInputs: request.SuppliedInputs,
	}, session)
	if err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case port.Staged <- &brokercontracts.StagedWorkflowResult{Reply: reply}:
		return nil
	}
}
