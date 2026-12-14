package artifactgeneration

import (
	"context"

	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func evaluateScaffold(ctx context.Context, submission facts.ScaffoldSubmission) (*RepositoryScaffoldInvocation, api.ScaffoldReply, error) {
	value, err := modelvalue.FromGo(submission)
	if err != nil {
		return nil, api.ScaffoldReply{}, err
	}
	invocation, err := NewRepositoryScaffoldInvocation(modelvalue.Slots{"submission": value}, nil)
	if err != nil {
		return nil, api.ScaffoldReply{}, err
	}
	state, err := invocation.Start(ctx)
	if err != nil {
		return nil, api.ScaffoldReply{}, err
	}
	reply, err := scaffoldReply(state)
	return invocation, reply, err
}
