package gateway

import (
	"context"
	"crypto/rand"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Review runs an admitted engineer call on fresh owner and provider lanes.
func (p ReviewProviders) Review(ctx context.Context, caller api.AuthenticatedCaller, request api.WorkflowCall, owner func(context.Context, bc.WorkflowDispatchPort) error) (api.WorkflowReply, error) {
	d := bc.WorkflowDispatch{InvocationId: rand.Text(), Caller: caller, Request: request}
	if err := p.selectReview(ctx, &d); err != nil {
		return nil, err
	}
	port, peer := newEngineerUC06Lane()
	run, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	var ownerErr error
	go func() { defer close(done); ownerErr = owner(run, port) }()
	defer func() { cancel(); <-done }()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-done:
		return nil, errors.New("review owner unavailable")
	case peer.Dispatch <- d:
	}
	close(peer.Dispatch)
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-done:
			if ownerErr == nil {
				ownerErr = errors.New("review stopped without result")
			}
			return nil, ownerErr
		case staged := <-peer.Staged:
			if staged == nil || len(staged.Effects) != 0 || staged.Reply == nil {
				return nil, errors.New("invalid review stage")
			}
			return staged.Reply, ctx.Err()
		case c := <-peer.ModelRequest:
			if err := p.reviewModel(ctx, d, peer, c); err != nil {
				return nil, err
			}
		case c := <-peer.RepositoryRequest:
			if err := p.reviewRepository(ctx, d, peer, c); err != nil {
				return nil, err
			}
		}
	}
}
