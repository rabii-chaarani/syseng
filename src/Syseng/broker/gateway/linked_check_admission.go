package gateway

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	review "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Admit binds the registration to the authenticated request before dispatch.
func (c LinkedCheck) Admit(ctx context.Context, caller api.AuthenticatedCaller, payload []byte) (*CheckAdmission, error) {
	if ctx == nil {
		return nil, errors.New("missing verification context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	call, ingress, err := engineeradmission.ConsumeVerification(ctx, caller, payload)
	if err != nil {
		return nil, err
	}
	id, err := newEngineerInvocationID()
	if err != nil {
		return nil, err
	}
	c.Target.Functions = slices.Clone(c.Target.Functions)
	r := review.ResolutionEvidence{Behaviour: call.Behaviour, CaseId: call.CaseId}
	switch {
	case c.Caller != caller || c.Model != call.Model || c.Repository != call.Repository || c.Behaviour != call.Behaviour || c.Target.CaseId != call.CaseId || c.Execute == nil || c.Assess == nil:
		r.Cause = new("no registered check for the selected case and scope")
	case call.RequestedBuild != nil && *call.RequestedBuild != c.Target.BuildId:
		r.Cause = new("requested build is unavailable")
	default:
		target := c.Target
		target.Functions = slices.Clone(target.Functions)
		r.Target = &target
	}
	return &CheckAdmission{ingress: ingress, lifetime: ctx, claimed: new(atomic.Bool), registration: c, dispatch: bc.WorkflowDispatch{Caller: caller, InvocationId: id, Request: call}, resolution: r}, nil
}
