package artifactgeneration

import (
	"context"

	agcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func runSourceGeneration(ctx context.Context, input agcontracts.SourceInvocationInput) (sysengcontracts.SourceGenerationReply, error) {
	invocation, err := NewSourceGenerationInvocation(nil, nil)
	if err != nil {
		return sysengcontracts.SourceGenerationReply{}, err
	}
	if _, err := invocation.Start(ctx); err != nil {
		return sysengcontracts.SourceGenerationReply{}, err
	}
	result, err := invocation.SendSourceInvocationInput(ctx, input)
	if err != nil {
		return sysengcontracts.SourceGenerationReply{}, err
	}
	return retainedSourceReply(result)
}
