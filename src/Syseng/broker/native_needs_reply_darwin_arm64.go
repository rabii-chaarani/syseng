package broker

import (
	"context"
	"encoding/json"
	"net"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Keep the checked frame private until the release transaction is current.
// For a failed check, no presentation or decision state exists.
func (n *nativeNeeds) writeReview(parent context.Context, conn *net.UnixConn, handler unixHandler, caller api.AuthenticatedCaller, request unixRequest) {
	ctx, cancel := context.WithTimeout(parent, n.timeout)
	defer cancel()
	deadline, _ := ctx.Deadline()
	if conn.SetWriteDeadline(deadline) != nil {
		return
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.SetWriteDeadline(time.Now()) })
	defer stop()
	n.mu.Lock()
	defer n.mu.Unlock()
	attempted := false
	send := func() error {
		current, err := n.resolve(ctx, conn)
		if err != nil || current != caller || caller != n.reviewer {
			return errNeedsUnavailable
		}
		payload, err := handler(ctx, caller, request.Payload)
		if err != nil || !json.Valid(payload) || ctx.Err() != nil {
			return errNeedsUnavailable
		}
		attempted = true
		return json.NewEncoder(conn).Encode(unixReply{Payload: payload})
	}
	err := n.withReviewAuthority(ctx, send)
	if err != nil && !attempted && ctx.Err() == nil {
		_ = json.NewEncoder(conn).Encode(unixReply{Error: "channel did not return a valid reply"})
	}
}

func (n *nativeNeeds) withReviewAuthority(ctx context.Context, send func() error) error {
	return n.installation.controller.WithActive(ctx, func() error {
		if n.failure == nil {
			return send()
		}
		found, err := n.failure.WithCurrentPolicy(ctx, n.failure.Attempt, func(context.Context, bc.StoredAttemptPolicy) error { return send() })
		if !found {
			return errNeedsUnavailable
		}
		return err
	})
}
