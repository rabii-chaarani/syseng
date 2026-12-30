//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"bytes"
	"context"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func (m *N1MachEndpoint) Accept(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.accepted || ctx.Err() != nil || m.wire == nil {
		m.wire.close()
		return ErrUnverified
	}
	hello, err := m.wire.receiveN1Hello(ctx, roleHello)
	if err != nil || len(hello) != 0 || m.wire.send(brokerHello, nil) != nil || ctx.Err() != nil || !m.live() {
		m.wire.close()
		return ErrUnverified
	}
	m.accepted = true
	return nil
}

func (m *N1MachEndpoint) Active() bool {
	if !m.mu.TryLock() {
		return false
	}
	defer m.mu.Unlock()
	return m.accepted && m.live()
}

func (m *N1MachEndpoint) Receive(ctx context.Context) (N1MachReceived, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var empty N1MachReceived
	if !m.accepted || ctx.Err() != nil || !m.live() || m.pending != nil && !m.pending.observed {
		m.wire.close()
		return empty, ErrUnverified
	}
	if m.pending != nil {
		m.pending = nil
	}
	data, err := m.wire.receiveN1(ctx, n1RoleWire)
	if err != nil {
		m.wire.close()
		return empty, ErrUnverified
	}
	frame, err := readSignedJSON[n1MachRoleFrame](data, m.role.Public)
	if err != nil || frame.Type != "message" || frame.MessageID == "" || frame.SessionID != m.manifest || len(frame.Payload) == 0 ||
		m.seenMessages[frame.MessageID] || m.seenProofs[frame.MessageID] || ctx.Err() != nil || !m.live() {
		m.wire.close()
		return empty, ErrUnverified
	}
	received, attempt, err := m.decodeMessage(frame)
	if err != nil {
		m.wire.close()
		return empty, ErrUnverified
	}
	received.MessageDigest = Digest(data)
	m.seenMessages[received.MessageID] = true
	m.pending = &n1MachPending{received: received, attempt: attempt}
	return cloneN1MachReceived(received), nil
}

func (m *N1MachEndpoint) decodeMessage(frame n1MachRoleFrame) (N1MachReceived, api.AgentAttempt, error) {
	var received N1MachReceived
	var attempt api.AgentAttempt
	base := N1MachReceived{Channel: m.role.Channel, MessageID: frame.MessageID, SessionID: frame.SessionID}
	if m.role.Channel == bc.UC01ManagedChannelAgentDispatch {
		var payload n1MachDispatchPayload
		if decodeSignedJSON(frame.Payload, &payload) != nil || !bytes.Equal(frame.Payload, signedJSON(payload)) ||
			payload.Type != "dispatch" || payload.MessageID != frame.MessageID || payload.SessionID != frame.SessionID {
			return received, attempt, ErrUnverified
		}
		call, err := observationwire.DecodeNativeDesignCall(payload.Request)
		fp, fpErr := observationwire.NativeDesignFingerprint(call)
		if err != nil || fpErr != nil || payload.Attempt.RequestFingerprint == nil || *payload.Attempt.RequestFingerprint != fp ||
			!n1MachAttemptMatches(m.spec, frame.SessionID, payload.Attempt) {
			return received, attempt, ErrUnverified
		}
		dispatch := api.AgentDispatch{Attempt: payload.Attempt, Request: call}
		if !bytes.Equal(frame.Payload, signedJSON(n1MachDispatchPayload{Type: "dispatch", MessageID: frame.MessageID,
			SessionID: frame.SessionID, Attempt: payload.Attempt, Request: signedJSON(call)})) {
			return received, attempt, ErrUnverified
		}
		base.Dispatch = &dispatch
		attempt = payload.Attempt
	} else if m.role.Channel == bc.UC01ManagedChannelHostObservation {
		var payload n1MachAttemptPayload
		if decodeSignedJSON(frame.Payload, &payload) != nil || !bytes.Equal(frame.Payload, signedJSON(payload)) ||
			payload.Type != "attempt" || payload.MessageID != frame.MessageID || payload.SessionID != frame.SessionID ||
			!n1MachAttemptMatches(m.spec, frame.SessionID, payload.Attempt) {
			return received, attempt, ErrUnverified
		}
		base.Attempt = &payload.Attempt
		attempt = payload.Attempt
	} else {
		return received, attempt, ErrUnverified
	}
	return base, attempt, nil
}
