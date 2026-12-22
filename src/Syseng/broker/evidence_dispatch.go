package broker

import (
	"context"

	"errors"
	"os"

	"strings"

	evidence "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// EvidenceProviders binds one immutable project revision and its trusted readers.
// Records serves an isolated lane per call against the same protected store.
type EvidenceProviders struct {
	Scope   bc.EvidenceScope
	Observe func(context.Context, bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error)
	Delta   evidence.ImpactDeltaProvider
	Model   func(context.Context, bc.ModelEvidencePort) error
	Entry   string
	Records func(context.Context, bc.ProjectRecordsPort) error
}

func evidenceEnabled() bool { return os.Getenv("SYSENG_ENABLE_REVIEW_EVIDENCE") == "1" }

func (e CatalogEndpoint) EvidenceDispatcher(p EvidenceProviders) (CatalogDispatch, error) {
	if !evidenceEnabled() || strings.TrimSpace(p.Scope.ProjectId) == "" || strings.TrimSpace(p.Scope.SnapshotId) == "" {
		return nil, errors.New("evidence profile unavailable")
	}
	e.Plan = func(call api.AgentDispatch) ([]gateway.ProtectedEffect, func() api.WorkflowReply) {
		var reply api.WorkflowReply
		read := gateway.ProtectedEffect{Attempt: call.Attempt, Permit: func(context.Context) bool { return evidenceEnabled() }, Apply: func(ctx context.Context) error {
			var err error
			reply, err = p.assess(ctx, call)
			return err
		}}
		return []gateway.ProtectedEffect{read}, func() api.WorkflowReply { return reply }
	}
	dispatch, err := e.Dispatcher()
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context, h api.HostObservationPort, call api.AgentDispatch, publish func(context.Context, api.WorkflowReply) error) error {
		if ctx == nil || !evidenceEnabled() || publish == nil || call.Attempt.Caller.Role != api.CallerRoleAgent || call.Attempt.Caller.ProjectId != p.Scope.ProjectId || isNilContractValue(call.Request) {
			return errors.New("invalid evidence request")
		}
		request, _, key := p.evidenceRequest(call.Request)
		_, examination := request.(api.ExamineCodebase)
		if request == nil || strings.TrimSpace(key) == "" || (!examination && key != p.Scope.SnapshotId) {
			return errors.New("unbound evidence selection")
		}
		call.Request = request
		published := false
		err := dispatch(ctx, h, call, func(fence context.Context, r api.WorkflowReply) error {
			if r == nil || !evidenceEnabled() || fence.Err() != nil {
				return errors.New("evidence publication unavailable")
			}
			published = true
			return publish(fence, r)
		})
		if err == nil && !published {
			return errors.New("evidence denied")
		}
		return err
	}, nil
}
