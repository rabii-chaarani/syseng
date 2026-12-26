//go:build syseng_codebasegraph && cgo

package broker

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type n1Lane interface {
	Receive(context.Context) (first.N1MachReceived, error)
	Publish(context.Context, string, api.DesignReply) (first.N1MachReplyReceipt, error)
}

type n1Lanes [2]n1Lane

// The first reader to finish need not be the dispatcher. Both endpoints
// stay associated with this attempt through the matching signed reply.
func (lanes n1Lanes) pair(ctx context.Context, routes *CodexAttemptRoutes, run func(api.AgentDispatch, api.AgentAttempt) error) error {
	if ctx.Err() != nil || routes == nil || !routes.scope.valid() || run == nil {
		return first.ErrUnverified
	}
	messages, err := lanes.receive(ctx)
	if err != nil {
		return err
	}
	d, h := messages[0], messages[1]
	if d.Channel != bc.UC01ManagedChannelAgentDispatch || h.Channel != bc.UC01ManagedChannelHostObservation ||
		d.SessionID != routes.scope.SessionID || h.SessionID != d.SessionID || d.MessageID == "" || h.MessageID == "" || d.MessageID == h.MessageID ||
		d.MessageDigest == "" || h.MessageDigest == "" || d.MessageDigest == h.MessageDigest || d.Dispatch == nil || d.Attempt != nil || h.Attempt == nil || h.Dispatch != nil {
		return first.ErrUnverified
	}
	if !routes.scope.matches(*h.Attempt) || !reflect.DeepEqual(d.Dispatch.Attempt, *h.Attempt) {
		return first.ErrUnverified
	}
	slot, err := routes.registerObservation(codexObservedAttempt{attempt: *h.Attempt, ctx: ctx})
	if err != nil {
		return err
	}
	defer routes.retireAttempt(h.Attempt.AttemptId, slot)
	dispatch, err := routes.registerDispatch(ctx, d.Dispatch.Attempt)
	if err != nil || dispatch != slot || awaitNativeSourceObservation(ctx, ctx, slot) != nil {
		return first.ErrUnverified
	}
	return run(*d.Dispatch, slot.observation.attempt)
}

func (lanes n1Lanes) receive(ctx context.Context) ([2]first.N1MachReceived, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var messages [2]first.N1MachReceived
	done := make(chan error, 2)
	for index, lane := range lanes {
		go func() {
			m, err := lane.Receive(ctx)
			if err != nil {
				cancel()
			}
			messages[index] = m
			done <- err
		}()
	}
	a, b := <-done, <-done
	if a != nil || b != nil || ctx.Err() != nil {
		return messages, first.ErrUnverified
	}
	return messages, nil
}

func (lanes n1Lanes) publish(ctx context.Context, session, attempt, effect string, payload []byte) error {
	var reply api.DesignReply
	if json.Unmarshal(payload, &reply) != nil || ctx.Err() != nil || effect == "" {
		return first.ErrUnverified
	}
	encoded, err := json.Marshal(reply)
	if err != nil || !bytes.Equal(encoded, payload) {
		return first.ErrUnverified
	}
	var previous first.N1MachReplyReceipt
	// Confirm the independent observation before releasing the Codex reply.
	for _, lane := range []n1Lane{lanes[1], lanes[0]} {
		ack, e := lane.Publish(ctx, effect, reply)
		if e != nil || ctx.Err() != nil || ack.AttemptID != attempt || ack.EffectID != effect || ack.SessionID != session ||
			ack.MessageID == "" || ack.AckMessageID == "" || ack.MessageID == previous.MessageID || ack.AckMessageID == previous.AckMessageID ||
			ack.ReplyDigest == "" || ack.ReplyDigest == previous.ReplyDigest || ack.PayloadDigest != first.Digest(payload) {
			return first.ErrUnverified
		}
		previous = ack
	}
	return nil
}
