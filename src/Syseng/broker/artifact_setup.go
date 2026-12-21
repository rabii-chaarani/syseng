package broker

import (
	"context"
	"errors"
	"os"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func artifactSetupEnabled() bool { return os.Getenv("SYSENG_ENABLE_ARTIFACT_SETUP") == "1" }

// ArtifactDispatcher binds a trusted setup profile to one immutable snapshot.
// Computation and publication each require current authority. No apply is staged.
func (e CatalogEndpoint) ArtifactDispatcher(adapter modeladapter.Adapter) (CatalogDispatch, error) {
	if !artifactSetupEnabled() {
		return nil, errors.New("artifact setup disabled")
	}
	e.Plan = func(call api.AgentDispatch) ([]gateway.ProtectedEffect, func() api.WorkflowReply) {
		var reply api.WorkflowReply
		compute := gateway.ProtectedEffect{Attempt: call.Attempt, Permit: func(context.Context) bool { return artifactSetupEnabled() }, Apply: func(ctx context.Context) error {
			var err error
			reply, err = computeSetup(ctx, adapter, call)
			return err
		}}
		return []gateway.ProtectedEffect{compute}, func() api.WorkflowReply { return reply }
	}
	dispatch, err := e.Dispatcher()
	if err != nil {
		return nil, err
	}
	return protectedSetup(dispatch), nil
}
