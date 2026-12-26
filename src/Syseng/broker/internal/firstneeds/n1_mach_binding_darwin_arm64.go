//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"bytes"
	"encoding/json"
	"fmt"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func n1MachAttemptMatches(spec InstallSpec, session string, attempt api.AgentAttempt) bool {
	return attempt.Caller == spec.Caller && attempt.ProfileId == spec.Profile && attempt.Operation == observationwire.DesignOperation &&
		attempt.ActualRoute == observationwire.DesignOperation && attempt.RequestFingerprint != nil && *attempt.RequestFingerprint != "" &&
		observationwire.MatchesSession(session, attempt.AttemptId)
}

func n1MachRequestMatches(spec InstallSpec, attempt api.AgentAttempt, request Request) bool {
	return request.Purpose != "renew" && request.Interview.Caller == spec.Caller && request.Interview.Exchange.InvocationId != "" &&
		request.Interview.Exchange.RequestId != "" && request.Exchange.InvocationId == request.Interview.Exchange.InvocationId && request.Exchange.RequestId != "" &&
		request.Interview.AdmittedAttemptId == attempt.AttemptId && attempt.RequestFingerprint != nil &&
		request.Interview.InterviewFingerprint == *attempt.RequestFingerprint
}

func n1MachReplyChallengeFor(spec InstallSpec, channel bc.UC01ManagedChannel, sessionID, endpointID, connectionID string,
	exchange bc.EvidenceExchange, attemptID, challengeID string, sender, recipient bc.UC01ManagedRoleLifetime) (bc.UC01ManagedMessageChallenge, bool) {
	if sessionID == "" || endpointID == "" || connectionID == "" || exchange.InvocationId == "" || exchange.RequestId == "" ||
		attemptID == "" || challengeID == "" || spec.State.PolicyRevision == "" {
		return bc.UC01ManagedMessageChallenge{}, false
	}
	effect := sourcepublication.ReplyEffectID(exchange.InvocationId)
	return bc.UC01ManagedMessageChallenge{ChallengeId: challengeID, Direction: bc.UC01ManagedMessageDirectionFromBroker,
		Sender: sender, Recipient: recipient,
		Scope: bc.UC01ManagedMessageScope{InstallationGeneration: spec.Installation, ProfileId: spec.Profile, SessionId: sessionID,
			EndpointIdentity: endpointID, AcceptedConnectionIdentity: connectionID, Channel: channel, Caller: spec.Caller,
			Exchange: exchange, Operation: observationwire.DesignOperation, AttemptId: attemptID,
			PolicyRevision: spec.State.PolicyRevision, ReplyEffectId: &effect}}, true
}

func decodeN1Challenge(data []byte) (n1MachChallengeBody, error) {
	var body n1MachChallengeBody
	if decodeSignedJSON(data, &body) != nil || !bytes.Equal(data, signedJSON(body)) || body.Challenge.Nonce == "" || body.ConnectionID == "" {
		return n1MachChallengeBody{}, ErrUnverified
	}
	return body, nil
}

func decodeN1Reply(data []byte) (n1MachReplyBody, error) {
	var body n1MachReplyBody
	if decodeSignedJSON(data, &body) != nil || !bytes.Equal(data, signedJSON(body)) {
		return n1MachReplyBody{}, ErrUnverified
	}
	return body, nil
}

func n1MachAckBytes(ack n1MachAck) []byte {
	ack.Signature = nil
	return append([]byte("syseng/n1/mach/reply-ack/v1\x00"), signedJSON(ack)...)
}

func n1MachBrokerLifetime(identity PilotProcess) bc.UC01ManagedRoleLifetime {
	return bc.UC01ManagedRoleLifetime{ProcessLifetimeIdentity: fmt.Sprintf("%d/%d", identity.PID, identity.Lifetime), RoleArtifactIdentity: identity.CodeHash}
}

func n1MachPeerLifetime(base *MachEndpoint) bc.UC01ManagedRoleLifetime {
	return bc.UC01ManagedRoleLifetime{ProcessLifetimeIdentity: fmt.Sprintf("%d/%d", base.wire.pin.PID, base.wire.stamp), RoleArtifactIdentity: base.wire.pin.Hash}
}

func n1MachRoleLifetime(identity PilotProcess) bc.UC01ManagedRoleLifetime {
	return bc.UC01ManagedRoleLifetime{ProcessLifetimeIdentity: fmt.Sprintf("%d/%d", identity.PID, identity.Lifetime), RoleArtifactIdentity: identity.CodeHash}
}

func cloneN1MachReceived(received N1MachReceived) N1MachReceived {
	clone := received
	if received.Dispatch != nil {
		dispatch := *received.Dispatch
		if data, err := json.Marshal(dispatch); err == nil {
			var payload struct {
				Attempt api.AgentAttempt `json:"attempt"`
				Request json.RawMessage  `json:"request"`
			}
			if decodeSignedJSON(data, &payload) == nil {
				if call, err := observationwire.DecodeNativeDesignCall(payload.Request); err == nil {
					dispatch.Request = call
					dispatch.Attempt = payload.Attempt
				}
			}
		}
		clone.Dispatch = &dispatch
	}
	if received.Attempt != nil {
		attempt := *received.Attempt
		if attempt.RequestFingerprint != nil {
			fingerprint := *attempt.RequestFingerprint
			attempt.RequestFingerprint = &fingerprint
		}
		clone.Attempt = &attempt
	}
	return clone
}

var _ Endpoint = (*N1MachEndpoint)(nil)
