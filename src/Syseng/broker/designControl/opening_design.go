package designcontrol

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// OpeningDesign evaluates the available problem-only input in its own occurrence.
func OpeningDesign(ctx context.Context, dispatch brokercontracts.WorkflowDispatch) (*brokercontracts.StagedWorkflowResult, string, string, error) {
	request, ok := dispatch.Request.(contracts.DesignCall)
	if !ok {
		return nil, "", "", errors.New("Design Control expected a typed DesignCall")
	}
	if _, err := observationwire.DesignFingerprint(request); err != nil {
		return nil, "", "", err
	}
	invocation, err := NewDesignInvocation(nil, nil)
	if err != nil {
		return nil, "", "", err
	}
	initial, err := invocation.Start(ctx)
	if err != nil {
		return nil, "", "", err
	}
	result, err := invocation.SendUC01DesignRequest(ctx, owner.UC01DesignRequest{
		ProblemInput: request.ProblemInput, FinalStageName: "Final validation",
	})
	if err != nil {
		return nil, "", "", err
	}

	staged, err := stageOpeningDesign(dispatch.InvocationId, result.Slots["latestResult"])
	return staged, initial.State, result.State, err
}

func stageOpeningDesign(invocation string, output modelvalue.Value) (*brokercontracts.StagedWorkflowResult, error) {
	typed, err := modelvalue.ToGo[owner.UC01DesignResult](output, nil)
	if err != nil {
		return nil, err
	}
	reply := contracts.DesignReply(typed)
	effect, _, err := sourcepublication.ForDesignReply(invocation, reply)
	if err != nil {
		return nil, err
	}
	return &brokercontracts.StagedWorkflowResult{Reply: reply, Effects: []brokercontracts.StagedEffect{effect}}, nil
}
