package gateway

import (
	"context"
	"errors"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Exchange forwards a single resolved check over the invocation’s private lanes.
func (a *CheckAdmission) Exchange(ctx context.Context, peer bc.WorkflowDispatchPortPeer, checks bc.VerificationExecutionPortPeer, done <-chan error) (api.LinkedVerificationReply, error) {
	var zero api.LinkedVerificationReply
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case peer.Dispatch <- a.dispatch:
	}
	if a.resolution.Target != nil {
		if err := a.forwardCheck(ctx, peer, checks, done); err != nil {
			return zero, err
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

func (a *CheckAdmission) forwardCheck(ctx context.Context, peer bc.WorkflowDispatchPortPeer, checks bc.VerificationExecutionPortPeer, done <-chan error) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return errors.Join(errors.New("review stopped before check"), err)
	case target := <-peer.CheckTarget:
		if !reflect.DeepEqual(target, a.resolution.Target) {
			return errors.New("unmatched check target")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case checks.Target <- *target:
		}
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case result := <-checks.Result:
		select {
		case <-ctx.Done():
			return ctx.Err()
		case peer.RunnerEvidence <- &result:
		}
	}
	return nil
}
