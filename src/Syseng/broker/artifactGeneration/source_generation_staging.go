package artifactgeneration

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func stageSourceReply(ctx context.Context, lane chan<- *brokercontracts.StagedWorkflowResult, dispatch brokercontracts.WorkflowDispatch, reply contracts.SourceGenerationReply) error {
	staged := &brokercontracts.StagedWorkflowResult{Reply: reply}
	if dispatch.Attempt != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
		effect, _, err := sourcepublication.ForReply(dispatch.InvocationId, reply)
		if err != nil {
			return err
		}
		staged.Effects = []brokercontracts.StagedEffect{effect}
	}
	return sendArtifactValue(ctx, lane, staged, "UC05 staged result")
}
