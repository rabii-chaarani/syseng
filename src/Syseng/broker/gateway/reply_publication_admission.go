package gateway

import (
	"context"
	"errors"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"unicode/utf8"
)

func (gateway *OperationGateway) admitReplyPublication(ctx context.Context, observed contracts.AgentAttempt, dispatch contracts.AgentDispatch, invocationID string, matchesOperation bool) (*SourcePublication, contracts.AttemptReport, error) {
	report := contracts.AttemptReport{AttemptId: observed.AttemptId}
	if ctx == nil || gateway == nil || invocationID == "" || !utf8.ValidString(invocationID) {
		return nil, report, errors.New("source admission requires an invocation, context, and gateway")
	}
	if !matchesOperation {
		var err error
		report.Decision, err = assessSourceAttempt(ctx, observedConditions(observed))
		return nil, report, err
	}
	authority, report, err := gateway.admitAttempt(ctx, observed, dispatch)
	if authority == nil {
		return nil, report, err
	}
	authority.invocationID = invocationID
	return &SourcePublication{authority: authority, check: checkedSourcePayload}, report, nil
}

func (gateway *OperationGateway) admitAttempt(ctx context.Context, observed contracts.AgentAttempt, dispatch contracts.AgentDispatch) (*sourcePublicationAuthority, contracts.AttemptReport, error) {
	report := contracts.AttemptReport{AttemptId: observed.AttemptId}
	dispatch.Attempt = copiedAttempt(dispatch.Attempt)
	conditions, revision, err := gateway.admitReplyConditions(ctx, observed, dispatch)
	if err != nil {
		return nil, report, err
	}
	report.Decision, err = assessSourceAttempt(ctx, conditions)
	if err != nil || report.Decision != "passed" {
		return nil, report, err
	}
	return &sourcePublicationAuthority{
		gateway: gateway, lifetime: ctx,
		attempt: dispatch.Attempt, passed: conditions, revision: revision,
	}, report, nil
}

func copiedAttempt(a contracts.AgentAttempt) contracts.AgentAttempt {
	if a.RequestFingerprint != nil {
		f := *a.RequestFingerprint
		a.RequestFingerprint = &f
	}
	return a
}
