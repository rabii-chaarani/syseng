package gateway

import (
	"context"
	"errors"
	"sync/atomic"
	"unicode/utf8"

	gatewaycontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// SourcePublication holds the gateway's one-use admission for a source reply.
type SourcePublication struct {
	authority *sourcePublicationAuthority
}

type sourcePublicationAuthority struct {
	gateway      *OperationGateway
	lifetime     context.Context
	invocationID string
	attempt      contracts.AgentAttempt
	passed       gatewaycontracts.AttemptConditions
	revision     string
	used         atomic.Bool
	evidence     atomic.Pointer[SourcePublicationEvidence]
}

// AdmitSourcePublication checks the independently observed source attempt before provider work.
func (gateway *OperationGateway) AdmitSourcePublication(ctx context.Context, observed contracts.AgentAttempt, dispatch contracts.AgentDispatch, invocationID string) (*SourcePublication, contracts.AttemptReport, error) {
	report := contracts.AttemptReport{AttemptId: observed.AttemptId}
	if ctx == nil || gateway == nil || invocationID == "" || !utf8.ValidString(invocationID) {
		return nil, report, errors.New("source admission requires an invocation, context, and gateway")
	}
	conditions, revision, err := gateway.admitSourceConditions(ctx, observed, dispatch)
	if err != nil {
		return nil, report, err
	}
	report.Decision, err = assessSourceAttempt(ctx, conditions)
	if err != nil || report.Decision != "passed" {
		return nil, report, err
	}
	attempt := dispatch.Attempt
	fingerprint := *attempt.RequestFingerprint
	attempt.RequestFingerprint = &fingerprint
	return &SourcePublication{authority: &sourcePublicationAuthority{
		gateway: gateway, lifetime: ctx, invocationID: invocationID,
		attempt: attempt, passed: conditions, revision: revision,
	}}, report, nil
}
