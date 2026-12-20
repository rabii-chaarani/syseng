package gateway

import (
	"context"
	"reflect"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution"
)

func (a *CheckAdmission) RunOwner(ctx context.Context, port bc.WorkflowDispatchPort) error {
	return owner.RunLinkedCheck(ctx, port, a.resolution, a.registration.Assess)
}

// Execute redeems a single admission after checking the registered target.
func (a *CheckAdmission) Execute(ctx context.Context, target bc.VerificationTarget) bc.RunnerObservation {
	if a == nil || a.claimed == nil || !a.claimed.CompareAndSwap(false, true) || a.expired() || ctx == nil {
		return bc.RunnerObservation{LaunchCause: new("verification admission expired or already used")}
	}
	run, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(a.lifetime, cancel)
	defer stop()
	stopIngress := context.AfterFunc(a.ingress, cancel)
	defer stopIngress()
	c := a.registration
	if a.resolution.Target == nil || !reflect.DeepEqual(target, c.Target) || c.Authorize == nil || ctx.Err() != nil {
		return bc.RunnerObservation{LaunchCause: new("check target is not authorized")}
	}
	proof := target
	proof.Functions = slices.Clone(target.Functions)
	if !c.Authorize(run, a.dispatch.InvocationId, proof) || run.Err() != nil || a.expired() {
		return bc.RunnerObservation{LaunchCause: new("check launch denied")}
	}
	return c.Execute(run, target)
}

func (a *CheckAdmission) expired() bool {
	return a.ingress.Err() != nil || a.lifetime.Err() != nil
}
