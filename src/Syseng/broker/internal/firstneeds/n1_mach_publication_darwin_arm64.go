//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"os"
)

func (m *N1MachEndpoint) Publish(ctx context.Context, effectID string, reply api.DesignReply) (N1MachReplyReceipt, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var empty N1MachReplyReceipt
	if ctx.Err() != nil || !m.live() || effectID == "" || m.pending == nil || !m.pending.admitted || !m.pending.proved || !m.pending.observed ||
		!m.pending.hasReplyChallenge || m.pending.replyChallengeUsed || m.pending.publishing || m.lastRequest.Purpose == "renew" ||
		m.pending.admission.Exchange.InvocationId == "" || m.pending.admission.Exchange.RequestId == "" || m.spec.State.PolicyRevision == "" ||
		m.pending.replyChallenge.Scope.Exchange != m.pending.admission.Exchange || m.pending.replyChallenge.Scope.PolicyRevision != m.spec.State.PolicyRevision ||
		m.pending.replyChallenge.Scope.ReplyEffectId == nil ||
		*m.pending.replyChallenge.Scope.ReplyEffectId != sourcepublication.ReplyEffectID(m.pending.admission.Exchange.InvocationId) ||
		effectID != sourcepublication.ReplyEffectID(m.pending.admission.Exchange.InvocationId) {
		return empty, ErrUnverified
	}
	m.pending.publishing = true
	messageID := rand.Text()
	replyBytes, err := json.Marshal(reply)
	if err != nil {
		m.wire.close()
		return empty, ErrUnverified
	}
	payloadDigest := Digest(replyBytes)
	replyBody := n1MachReplyBody{MessageID: messageID, SessionID: m.pending.received.SessionID,
		AttemptID: m.pending.attempt.AttemptId, RequestMessageID: m.pending.received.MessageID, ConnectionID: m.connection,
		EffectID: effectID, Reply: reply}
	proof := m.pending.replyChallenge
	proof.MessageIdentity = messageID
	proof.CanonicalFingerprint = payloadDigest
	replyBody.Proof = proof
	body, err := json.Marshal(replyBody)
	if err != nil {
		m.wire.close()
		return empty, ErrUnverified
	}
	data, err := marshalSignedFrame(n1MachBrokerFrame{Type: "reply", Body: body}, m.brokerKey)
	if err != nil {
		m.wire.close()
		return empty, ErrUnverified
	}
	replyDigest := Digest(data)
	if m.wire.send(n1BrokerWire, data) != nil || !m.live() {
		m.wire.close()
		return empty, ErrUnverified
	}
	data, err = m.wire.receiveN1(ctx, n1RoleWire)
	var ack n1MachAck
	if err != nil || decodeSignedJSON(data, &ack) != nil || !bytes.Equal(data, signedJSON(ack)) || ack.Type != "ack" ||
		ack.MessageID != messageID || ack.SessionID != m.pending.received.SessionID || ack.AttemptID != m.pending.attempt.AttemptId ||
		ack.EffectID != effectID || ack.ReplyDigest != replyDigest || ack.AckMessageID == "" ||
		ack.ReplyChallengeID != m.pending.replyChallenge.ChallengeId || !bytes.Equal(signedJSON(ack.ReplyChallenge), signedJSON(proof)) ||
		!ed25519.Verify(m.role.Public, n1MachAckBytes(ack), ack.Signature) || ctx.Err() != nil || !m.live() {
		m.wire.close()
		return empty, ErrUnverified
	}
	m.pending.replyChallengeUsed = true
	receipt := N1MachReplyReceipt{MessageID: messageID, SessionID: m.pending.received.SessionID,
		AttemptID: m.pending.attempt.AttemptId, EffectID: effectID, ReplyDigest: replyDigest,
		PayloadDigest: payloadDigest, AckMessageID: ack.AckMessageID, ReplyChallengeID: proof.ChallengeId}
	confirm, err := json.Marshal(receipt)
	if err != nil || m.sendBroker("ack-confirmed", confirm) != nil || ctx.Err() != nil || !m.live() {
		m.wire.close()
		return empty, ErrUnverified
	}
	return receipt, nil
}

func (m *N1MachEndpoint) sendBroker(kind string, body []byte) error {
	frame := n1MachBrokerFrame{Type: kind, Body: bytes.Clone(body)}
	data, err := marshalSignedFrame(frame, m.brokerKey)
	if err != nil || m.wire.send(n1BrokerWire, data) != nil {
		return ErrUnverified
	}
	return nil
}

func (m *N1MachEndpoint) matches(c Challenge) bool {
	return c.Installation == m.spec.Installation && c.Manifest == m.manifest && c.Channel == m.role.Channel
}

func (m *N1MachEndpoint) proveMessage(ctx context.Context, role Role, request Request, challenge Challenge) (bc.UC01ManagedMessageEvidence, error) {
	reply, err := m.Respond(ctx, challenge)
	if err != nil || !ed25519.Verify(role.Public, challenge.Bytes(), reply) {
		return bc.UC01ManagedMessageEvidence{}, ErrUnverified
	}
	evidence, err := m.Observe(ctx, role, request)
	if err != nil || evidence.Enrollment.PeerProcessId != role.PID || evidence.Enrollment.Channel != role.Channel {
		return bc.UC01ManagedMessageEvidence{}, ErrUnverified
	}
	evidence.LaunchProof.Enrollment.PublicVerificationKeyId = Digest(role.Public)
	evidence.LaunchProof.ChallengeConsumptionId = Digest(reply)
	return evidence, nil
}

func (m *N1MachEndpoint) live() bool {
	if m.wire == nil || !m.wire.live() {
		return false
	}
	actual, err := PilotProcessIdentity(os.Getpid(), os.Geteuid(), os.Getegid())
	return err == nil && actual == m.brokerIdentity
}

func (m *N1MachEndpoint) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.base != nil {
		m.base.Close()
	} else if m.wire != nil {
		m.wire.close()
	}
	clear(m.brokerKey)
}
