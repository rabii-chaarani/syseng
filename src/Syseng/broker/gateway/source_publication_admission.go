package gateway

import (
	"context"
	"sync/atomic"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

	gatewaycontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// SourcePublication holds the gateway's one-use admission for a source reply.
type SourcePublication struct {
	authority *sourcePublicationAuthority
	check     func(string, *brokercontracts.StagedWorkflowResult) ([]byte, error)
}

type sourcePublicationAuthority struct {
	gateway      *OperationGateway
	lifetime     context.Context
	invocationID string
	attempt      contracts.AgentAttempt
	passed       gatewaycontracts.AttemptConditions
	revision     string
	used         atomic.Bool
	firstStarted atomic.Bool
	draft        bool
	standalone   bool
	draftSettled atomic.Pointer[contracts.DesignReply]
	evidence     atomic.Pointer[SourcePublicationEvidence]
}

// AdmitSourcePublication checks the independently observed source attempt before provider work.
func (gateway *OperationGateway) AdmitSourcePublication(ctx context.Context, observed contracts.AgentAttempt, dispatch contracts.AgentDispatch, invocationID string) (*SourcePublication, contracts.AttemptReport, error) {
	_, value := dispatch.Request.(contracts.GenerateSource)
	_, pointer := dispatch.Request.(*contracts.GenerateSource)
	return gateway.admitReplyPublication(ctx, observed, dispatch, invocationID, value || pointer)
}
