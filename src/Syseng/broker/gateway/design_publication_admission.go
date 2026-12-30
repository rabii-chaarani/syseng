package gateway

import (
	"context"
	"errors"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// AdmitDesignPublication uses the same independent attempt and current-policy gates as other native replies.
func (gateway *OperationGateway) AdmitDesignPublication(ctx context.Context, observed contracts.AgentAttempt,
	dispatch contracts.AgentDispatch, invocationID string) (*SourcePublication, contracts.AttemptReport, error) {
	call, ok := dispatch.Request.(contracts.DesignCall)
	if !ok || dispatch.Attempt.Operation != observationwire.DesignOperation {
		return nil, contracts.AttemptReport{}, errors.New("design admission requires a typed design call")
	}
	if call.Draft != nil {
		fp, err := observationwire.NativeDesignFingerprint(call)
		if err != nil || dispatch.Attempt.RequestFingerprint == nil || *dispatch.Attempt.RequestFingerprint != fp {
			return nil, contracts.AttemptReport{}, errors.New("invalid draft admission")
		}
	}
	reply, report, err := gateway.admitReplyPublication(ctx, observed, dispatch, invocationID, true)
	if reply == nil || err != nil {
		return nil, report, err
	}
	reply.check = checkedDesignPayload
	if observationwire.StandaloneDesignEnabled() {
		reply.authority.standalone = true
		reply.authority.draft = true
		reply.check = reply.checkedDraftPayload
		return reply, report, nil
	}
	if call.Draft != nil {
		reply.authority.draft = true
		reply.check = reply.checkedDraftPayload
	}
	return reply, report, nil
}
