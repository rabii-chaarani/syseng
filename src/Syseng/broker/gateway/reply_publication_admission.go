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
	conditions, revision, err := gateway.admitReplyConditions(ctx, observed, dispatch)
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
	}, check: checkedSourcePayload}, report, nil
}
