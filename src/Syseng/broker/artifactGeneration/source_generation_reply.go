package artifactgeneration

import (
	"errors"
	"fmt"
	agcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	modelruntime "github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	modelvalue "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func retainedSourceReply(result modelruntime.Snapshot) (sysengcontracts.SourceGenerationReply, error) {
	var reply sysengcontracts.SourceGenerationReply
	switch result.State {
	case "blocked", "delivered", "deliveredIncomplete":
	case "executionFailed":
		message, err := modelvalue.ToGo[*string](result.Slots["executionFault"], nil)
		if err == nil && message != nil {
			return reply, fmt.Errorf("UC05 source emission: %s", *message)
		}
		return reply, errors.New("UC05 lifecycle reported an emission fault")
	default:
		return reply, fmt.Errorf("UC05 lifecycle ended in unexpected state %q", result.State)
	}
	return projectSourceReply(result)
}

func projectSourceReply(result modelruntime.Snapshot) (sysengcontracts.SourceGenerationReply, error) {
	outcome, err := modelvalue.ToGo[*agcontracts.GenerationReply](result.Slots["reply"], nil)
	if err != nil || outcome == nil {
		return sysengcontracts.SourceGenerationReply{}, errors.New("UC05 lifecycle has no typed retained reply")
	}
	files, err := modelvalue.ToGo[modelvalue.List[brokercontracts.SourceFile]](result.Slots["files"], nil)
	if err != nil {
		return sysengcontracts.SourceGenerationReply{}, fmt.Errorf("decode UC05 retained files: %w", err)
	}
	return sysengcontracts.SourceGenerationReply{
		Files: files, ReplyLanguage: outcome.ReplyLanguage, ReturnedFiles: outcome.ReturnedFiles,
		RemainingImplementation: outcome.RemainingImplementation, AffectedParts: outcome.AffectedParts,
		UnresolvedDependencies: outcome.UnresolvedDependencies, Blockers: outcome.Blockers, Incomplete: outcome.Incomplete,
	}, nil
}
