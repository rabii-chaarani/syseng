//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (m *N1MachEndpoint) Respond(ctx context.Context, challenge Challenge) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if ctx.Err() != nil || !m.accepted || !m.live() || !m.matches(challenge) || challenge.Nonce == "" || m.seenChallenges[challenge.Nonce] {
		m.wire.close()
		return nil, ErrUnverified
	}
	renew := challenge.Request.Purpose == "renew"
	if renew {
		if m.pending != nil || len(m.seenMessages) != 0 || challenge.Request != renewalProbe(m.spec.Caller, m.manifest) {
			m.wire.close()
			return nil, ErrUnverified
		}
	} else if m.pending == nil || !n1MachRequestMatches(m.spec, m.pending.attempt, challenge.Request) ||
		!m.pending.admitted && (challenge.Request.Purpose != "admit" || challenge.Request.Interview.Exchange != challenge.Request.Exchange) ||
		m.pending.admitted && challenge.Request.Purpose == "admit" {
		m.wire.close()
		return nil, ErrUnverified
	}
	messageID, messageDigest := "", ""
	if !renew {
		messageID, messageDigest = m.pending.received.MessageID, m.pending.received.MessageDigest
	}
	body, err := json.Marshal(n1MachChallengeBody{Challenge: challenge, MessageID: messageID,
		MessageDigest: messageDigest, ConnectionID: m.connection})
	if err != nil || m.sendBroker("challenge", body) != nil || !m.live() {
		m.wire.close()
		return nil, ErrUnverified
	}
	data, err := m.wire.receiveN1(ctx, n1RoleWire)
	proof, err := readSignedJSON[n1MachProofBody](data, m.role.Public)
	if err != nil || proof.Type != "proof" || proof.MessageID == "" || proof.SessionID != m.manifest ||
		proof.SourceMessageID != messageID || proof.SourceMessageDigest != messageDigest || proof.ConnectionID != m.connection ||
		!bytes.Equal(proof.Challenge.Bytes(), challenge.Bytes()) || len(proof.ChallengeSignature) != ed25519.SignatureSize ||
		m.seenProofs[proof.MessageID] || m.seenMessages[proof.MessageID] ||
		!ed25519.Verify(m.role.Public, challenge.Bytes(), proof.ChallengeSignature) || ctx.Err() != nil || !m.live() {
		m.wire.close()
		return nil, ErrUnverified
	}
	if renew {
		if proof.ReplyChallenge != nil {
			m.wire.close()
			return nil, ErrUnverified
		}
	} else if !m.pending.admitted {
		if proof.ReplyChallenge == nil {
			m.wire.close()
			return nil, ErrUnverified
		}
		want, ok := n1MachReplyChallengeFor(m.spec, m.role.Channel, m.manifest, m.base.wire.pin.Service,
			m.connection, challenge.Request.Exchange, m.pending.attempt.AttemptId, proof.ReplyChallenge.ChallengeId,
			n1MachBrokerLifetime(m.brokerIdentity), n1MachPeerLifetime(m.base))
		if !ok || !bytes.Equal(signedJSON(*proof.ReplyChallenge), signedJSON(want)) || m.seenReplyChallenges[proof.ReplyChallenge.ChallengeId] {
			m.wire.close()
			return nil, ErrUnverified
		}
	} else if !m.pending.hasReplyChallenge || proof.ReplyChallenge == nil ||
		!bytes.Equal(signedJSON(*proof.ReplyChallenge), signedJSON(m.pending.replyChallenge)) {
		m.wire.close()
		return nil, ErrUnverified
	}
	m.seenChallenges[challenge.Nonce] = true
	m.seenProofs[proof.MessageID] = true
	m.lastRequest = challenge.Request
	proofMessage := N1MachReceived{Channel: m.role.Channel, MessageID: proof.MessageID, SessionID: proof.SessionID, MessageDigest: Digest(data)}
	m.lastProof = proofMessage
	if !renew {
		m.pending.proved = true
		m.pending.request = challenge.Request
		m.pending.proof = proofMessage
		if challenge.Request.Purpose == "admit" {
			m.pending.admission = challenge.Request
			m.pending.replyChallenge = *proof.ReplyChallenge
			m.pending.hasReplyChallenge = true
			m.seenReplyChallenges[proof.ReplyChallenge.ChallengeId] = true
			m.pending.admitted = true
		}
	}
	return bytes.Clone(proof.ChallengeSignature), nil
}

func (m *N1MachEndpoint) Observe(ctx context.Context, role Role, request Request) (bc.UC01ManagedMessageEvidence, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var empty bc.UC01ManagedMessageEvidence
	if ctx.Err() != nil || !m.live() || role.Channel != m.role.Channel || role.PID != m.role.PID ||
		!bytes.Equal(role.Public, m.role.Public) || request != m.lastRequest {
		m.wire.close()
		return empty, ErrUnverified
	}
	if request.Purpose != "renew" && (m.pending == nil || !m.pending.proved || !n1MachRequestMatches(m.spec, m.pending.attempt, request)) {
		m.wire.close()
		return empty, ErrUnverified
	}
	base := m.base
	if base == nil {
		return empty, ErrUnverified
	}
	evidence := base.evidence(request, m.brokerIdentity.CodeHash)
	proof := m.lastProof
	if request.Purpose != "renew" {
		proof = m.pending.proof
		m.pending.observed = true
	}
	if proof.MessageID == "" || proof.MessageDigest == "" || proof.SessionID != m.manifest {
		m.wire.close()
		return empty, ErrUnverified
	}
	evidence.Received.MessageIdentity = proof.MessageID
	evidence.Received.CanonicalLaneMessageDigest = proof.MessageDigest
	return evidence, nil
}
