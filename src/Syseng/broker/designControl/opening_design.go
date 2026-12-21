package designcontrol

import (
	"context"
	"errors"
	"os"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// OpeningDesign evaluates the initial interview in its provider-free occurrence.
func OpeningDesign(ctx context.Context, dispatch brokercontracts.WorkflowDispatch) (*brokercontracts.StagedWorkflowResult, OpeningDesignTrace, error) {
	return openingDesign(ctx, dispatch, os.Getenv("SYSENG_ENABLE_GUIDED_DESIGN") == "1")
}

// GuidedOpeningDesign enables focused prompts and keeps the needs draft private to the owner.
func GuidedOpeningDesign(ctx context.Context, dispatch brokercontracts.WorkflowDispatch) (*brokercontracts.StagedWorkflowResult, OpeningDesignTrace, error) {
	return openingDesign(ctx, dispatch, true)
}

func openingDesign(ctx context.Context, dispatch brokercontracts.WorkflowDispatch, guided bool) (*brokercontracts.StagedWorkflowResult, OpeningDesignTrace, error) {
	request, ok := dispatch.Request.(contracts.DesignCall)
	if !ok {
		return nil, OpeningDesignTrace{}, errors.New("Design Control expected a typed DesignCall")
	}
	if _, err := observationwire.DesignFingerprint(request); err != nil {
		return nil, OpeningDesignTrace{}, err
	}
	invocation, err := NewDesignInvocation(nil, nil)
	if err != nil {
		return nil, OpeningDesignTrace{}, err
	}
	initial, err := invocation.Start(ctx)
	if err != nil {
		return nil, OpeningDesignTrace{}, err
	}
	result, err := invocation.SendUC01DesignRequest(ctx, owner.UC01DesignRequest{
		ProblemInput: request.ProblemInput, NeedsInput: request.NeedsInput, FinalStageName: "Final validation",
	})
	if err != nil {
		return nil, OpeningDesignTrace{}, err
	}
	trace := observeOpeningDesign(initial.State, result)
	typed, err := modelvalue.ToGo[owner.UC01DesignResult](result.Slots["latestResult"], nil)
	if err != nil {
		return nil, trace, err
	}
	if guided {
		if err := guideInterview(request, &trace); err != nil {
			return nil, trace, err
		}
	}
	staged, err := stageOpeningDesign(dispatch.InvocationId, typed, trace)
	return staged, trace, err
}
