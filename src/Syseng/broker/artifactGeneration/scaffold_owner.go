package artifactgeneration

import (
	"context"

	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ScaffoldEvidence binds the independently prepared lifecycle input to the
// original model request and its resolved immutable selection. The trusted
// peer owns these facts and must keep them stable until the owner returns.
type ScaffoldEvidence struct {
	InvocationID string
	Caller       api.AuthenticatedCaller
	Requested    api.ModelSelection
	Selection    ports.BoundModelSelection
	Submission   facts.ScaffoldSubmission
}

// RunScaffoldOwner consumes one admitted dispatch. The caller supplies trusted
// model facts for this invocation and retains the lifecycle for observation.
// Staging a scaffold never applies it to a repository.
func RunScaffoldOwner(ctx context.Context, port ports.WorkflowDispatchPort, evidence ScaffoldEvidence) (*RepositoryScaffoldInvocation, error) {
	if err := evidence.receive(ctx, port); err != nil {
		return nil, err
	}
	invocation, reply, err := evaluateScaffold(ctx, evidence.Submission)
	if err != nil {
		return nil, err
	}
	stage := &ports.StagedWorkflowResult{Reply: reply}
	if err := sendArtifactValue(ctx, port.Staged, stage, "UC04 staged result"); err != nil {
		return nil, err
	}
	return invocation, nil
}
