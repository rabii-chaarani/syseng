//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"context"
	"crypto/rand"
	"encoding/json"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func (c *N1MachClient) SendDispatch(ctx context.Context, dispatch api.AgentDispatch) (N1MachReceived, error) {
	if c.role.Channel != bc.UC01ManagedChannelAgentDispatch {
		return N1MachReceived{}, ErrUnverified
	}
	call, ok := dispatch.Request.(api.DesignCall)
	if !ok || dispatch.Attempt.RequestFingerprint == nil {
		return N1MachReceived{}, ErrUnverified
	}
	fingerprint, err := observationwire.NativeDesignFingerprint(call)
	if err != nil || fingerprint != *dispatch.Attempt.RequestFingerprint || !n1MachAttemptMatches(c.spec, c.manifest, dispatch.Attempt) {
		return N1MachReceived{}, ErrUnverified
	}
	request, err := json.Marshal(call)
	if err != nil {
		return N1MachReceived{}, ErrUnverified
	}
	return c.sendMessage(ctx, n1MachDispatchPayload{Type: "dispatch", Attempt: dispatch.Attempt, Request: request})
}

func (c *N1MachClient) SendAttempt(ctx context.Context, attempt api.AgentAttempt) (N1MachReceived, error) {
	if c.role.Channel != bc.UC01ManagedChannelHostObservation || !n1MachAttemptMatches(c.spec, c.manifest, attempt) {
		return N1MachReceived{}, ErrUnverified
	}
	return c.sendMessage(ctx, n1MachAttemptPayload{Type: "attempt", Attempt: attempt})
}

func (c *N1MachClient) Hello(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.helloLocked(ctx)
}

func (c *N1MachClient) helloLocked(ctx context.Context) error {
	if ctx.Err() != nil {
		return ErrUnverified
	}
	if c.hello {
		return nil
	}
	if !c.live() || c.wire.send(roleHello, nil) != nil {
		c.wire.close()
		return ErrUnverified
	}
	hello, err := c.wire.receiveN1Hello(ctx, brokerHello)
	if err != nil || len(hello) != 0 || ctx.Err() != nil || !c.live() {
		c.wire.close()
		return ErrUnverified
	}
	c.hello = true
	return nil
}

func (c *N1MachClient) sendMessage(ctx context.Context, payload any) (N1MachReceived, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var empty N1MachReceived
	if ctx.Err() != nil || c.current != nil && !c.current.observed || !c.live() {
		return empty, ErrUnverified
	}
	if c.helloLocked(ctx) != nil {
		return empty, ErrUnverified
	}
	messageID := rand.Text()
	var body any
	switch value := payload.(type) {
	case n1MachDispatchPayload:
		value.MessageID, value.SessionID = messageID, c.manifest
		body = value
		payload = value
		c.signer.expected = *value.Attempt.RequestFingerprint
	case n1MachAttemptPayload:
		value.MessageID, value.SessionID = messageID, c.manifest
		body = value
		payload = value
		c.signer.expected = *value.Attempt.RequestFingerprint
	default:
		return empty, ErrUnverified
	}
	data, err := marshalSignedFrame(n1MachRoleFrame{Type: "message", MessageID: messageID, SessionID: c.manifest, Payload: signedJSON(body)}, c.roleKey)
	if err != nil || c.wire.send(n1RoleWire, data) != nil || !c.live() {
		c.wire.close()
		return empty, ErrUnverified
	}
	received := N1MachReceived{Channel: c.role.Channel, MessageID: messageID, SessionID: c.manifest, MessageDigest: Digest(data)}
	switch value := payload.(type) {
	case n1MachDispatchPayload:
		call, err := observationwire.DecodeNativeDesignCall(value.Request)
		if err != nil {
			return empty, ErrUnverified
		}
		dispatch := api.AgentDispatch{Attempt: value.Attempt, Request: call}
		received.Dispatch = &dispatch
		c.current = &n1MachPending{received: cloneN1MachReceived(received), attempt: value.Attempt}
	case n1MachAttemptPayload:
		attempt := value.Attempt
		received.Attempt = &attempt
		c.current = &n1MachPending{received: cloneN1MachReceived(received), attempt: attempt}
	}
	return cloneN1MachReceived(received), nil
}
