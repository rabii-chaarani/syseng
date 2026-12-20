package gateway

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"sync/atomic"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution"
	review "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// LinkedCheck is trusted broker configuration, never decoded from a request.
// Execute supervises one isolated check and returns evidence, never a verdict.
type LinkedCheck struct {
	Caller     api.AuthenticatedCaller
	Model      api.ModelSelection
	Repository api.SnapshotSelection
	Behaviour  string
	Target     bc.VerificationTarget
	Authorize  func(context.Context, string, bc.VerificationTarget) bool
	Execute    func(context.Context, bc.VerificationTarget) bc.RunnerObservation
	Assess     owner.AssessCheck
}

type CheckAdmission struct {
	lifetime     context.Context
	claimed      *atomic.Bool
	registration LinkedCheck
	dispatch     bc.WorkflowDispatch
	resolution   review.ResolutionEvidence
}

func (c LinkedCheck) Admit(ctx context.Context, caller api.AuthenticatedCaller, payload []byte) (*CheckAdmission, error) {
	if ctx == nil {
		return nil, errors.New("missing verification context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	call, err := engineeradmission.ConsumeVerification(ctx, caller, payload)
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
	return &CheckAdmission{lifetime: ctx, claimed: new(atomic.Bool), registration: c, dispatch: bc.WorkflowDispatch{Caller: caller, InvocationId: id, Request: call}, resolution: r}, nil
}

func (a *CheckAdmission) RunOwner(ctx context.Context, port bc.WorkflowDispatchPort) error {
	return owner.RunLinkedCheck(ctx, port, a.resolution, a.registration.Assess)
}

func (a *CheckAdmission) Execute(ctx context.Context, target bc.VerificationTarget) bc.RunnerObservation {
	if a == nil || a.claimed == nil || !a.claimed.CompareAndSwap(false, true) || a.lifetime.Err() != nil || ctx == nil {
		return bc.RunnerObservation{LaunchCause: new("verification admission expired or already used")}
	}
	run, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(a.lifetime, cancel)
	defer stop()
	c := a.registration
	if a.resolution.Target == nil || !reflect.DeepEqual(target, c.Target) || c.Authorize == nil || ctx.Err() != nil {
		return bc.RunnerObservation{LaunchCause: new("check target is not authorized")}
	}
	proof := target
	proof.Functions = slices.Clone(target.Functions)
	if !c.Authorize(run, a.dispatch.InvocationId, proof) || run.Err() != nil || a.lifetime.Err() != nil {
		return bc.RunnerObservation{LaunchCause: new("check launch denied")}
	}
	return c.Execute(run, target)
}

func (a *CheckAdmission) Exchange(ctx context.Context, peer bc.WorkflowDispatchPortPeer, checks bc.VerificationExecutionPortPeer, done <-chan error) (api.LinkedVerificationReply, error) {
	var zero api.LinkedVerificationReply
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case peer.Dispatch <- a.dispatch:
	}
	if a.resolution.Target != nil {
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case err := <-done:
			return zero, errors.Join(errors.New("review stopped before check"), err)
		case target := <-peer.CheckTarget:
			if !reflect.DeepEqual(target, a.resolution.Target) {
				return zero, errors.New("unmatched check target")
			}
			select {
			case <-ctx.Done():
				return zero, ctx.Err()
			case checks.Target <- *target:
			}
		}
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case result := <-checks.Result:
			select {
			case <-ctx.Done():
				return zero, ctx.Err()
			case peer.RunnerEvidence <- &result:
			}
		}
	}
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case err := <-done:
		return zero, errors.Join(errors.New("review stopped without a reply"), err)
	case stage := <-peer.Staged:
		if stage == nil || len(stage.Effects) != 0 {
			return zero, errors.New("invalid staged verification result")
		}
		reply, ok := stage.Reply.(api.LinkedVerificationReply)
		if !ok {
			return zero, errors.New("unexpected verification reply")
		}
		return reply, ctx.Err()
	}
}
