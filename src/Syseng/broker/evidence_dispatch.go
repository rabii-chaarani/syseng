package broker

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"slices"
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

func (p EvidenceProviders) evidenceRequest(call api.AgentCall) (api.AgentCall, string, string) {
	switch r := contractValue(call).(type) {
	case api.SelectTests:
		r.ChangedPaths = slices.Clone(r.ChangedPaths)
		return r, "UC11", r.Repository.SnapshotKey
	case api.AssessChangeImpact:
		r.Targets = slices.Clone(r.Targets)
		if r.Change != nil {
			r.Change = new(*r.Change)
		}
		return r, "UC12", r.Repository.SnapshotKey
	case api.LocateEditTargets:
		r.Intent.RequiredRoles = slices.Clone(r.Intent.RequiredRoles)
		r.Intent.OpenQuestions = slices.Clone(r.Intent.OpenQuestions)
		return r, "UC13", r.Repository.SnapshotKey
	case api.ValidateDrafts:
		if strings.TrimSpace(r.ExaminationId) == "" || len(r.Drafts) == 0 {
			return nil, "", ""
		}
		r.Drafts = slices.Clone(r.Drafts)
		return r, "UC14", p.Scope.SnapshotId
	case api.ExamineCodebase:
		if r.Scope != nil {
			r.Scope = new(*r.Scope)
		}
		return r, "UC14", r.Repository.SnapshotKey
	}
	return nil, "", ""
}

func (p EvidenceProviders) assess(ctx context.Context, call api.AgentDispatch) (api.WorkflowReply, error) {
	request, uc, key := p.evidenceRequest(call.Request)
	if exam, ok := request.(api.ExamineCodebase); ok && key != p.Scope.SnapshotId {
		const gap = "The requested revision is unavailable. Provide access to that revision or select an accessible snapshot."
		return api.ExaminationReply{SnapshotId: &key, Scope: exam.Scope, Gaps: []string{gap}, Clarification: []string{gap}}, nil
	}
	owner := ReviewEvidenceOwner(uc)
	if owner == nil {
		return nil, errors.New("no evidence owner")
	}
	if uc == "UC12" && p.Delta != nil {
		owner = func(ctx context.Context, port bc.WorkflowDispatchPort) error {
			return evidence.RunImpactOwnerWithDeltaProvider(ctx, port, p.Delta)
		}
	}
	d := bc.WorkflowDispatch{InvocationId: rand.Text(), Caller: call.Attempt.Caller, Attempt: &call.Attempt, Request: call.Request.(api.WorkflowCall), RepositoryEvidenceScope: &p.Scope}
	if _, ok := call.Request.(api.ValidateDrafts); ok {
		d.ModelEvidenceSelection = &bc.BoundModelSelection{Scope: p.Scope, ModelEntry: p.Entry}
	}
	return p.runEvidence(ctx, d, uc, owner)
}
