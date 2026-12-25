//go:build syseng_pilot

package firstneeds

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// The isolated rehearsal has one read-only input. Neither endpoint accepts
// a caller-selected request, reply, signing key or effect.
const pilotInput = `{"problemInput":{"text":"Help developers see which code and tests support a graph answer","supportingMaterialReferences":[]}}`

type pilotMessage struct {
	MessageID string
	Session   string
	Payload   json.RawMessage
}

func pilotJSON(value any) []byte {
	b, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	return b
}

func pilotAttempt(e PilotEnrollment, fp string) api.AgentAttempt {
	return api.AgentAttempt{
		Caller:    api.AuthenticatedCaller{PrincipalId: "pilot-agent", ProjectId: "codebaseGraph", Role: api.CallerRoleAgent},
		ProfileId: "codebasegraph-rehearsal", AttemptId: "attempt/" + e.Generation,
		Operation: observationwire.DesignOperation, ActualRoute: observationwire.DesignOperation, RequestFingerprint: &fp,
	}
}

func pilotProofBody(e PilotEnrollment, role PilotRoleEnrollment) []byte {
	// Each enrolled process parses its own input and computes its own fingerprint.
	call, err := observationwire.DecodeNativeDesignCall([]byte(pilotInput))
	if err != nil {
		return nil
	}
	fp, err := observationwire.NativeDesignFingerprint(call)
	if err != nil {
		return nil
	}
	attempt := pilotAttempt(e, fp)
	payload := pilotJSON(attempt)
	if role.Channel == bc.UC01ManagedChannelAgentDispatch {
		payload = pilotJSON(api.AgentDispatch{Attempt: attempt, Request: call})
	}
	return pilotJSON(pilotMessage{rand.Text(), Digest(e.Bytes()), payload})
}

// Decode the dispatch first. The reported observation must match this actual
// call, including the attempt and the separately computed fingerprint.
func pilotDispatch(e PilotEnrollment, data []byte) (api.AgentAttempt, error) {
	var d struct {
		Attempt api.AgentAttempt
		Request json.RawMessage
	}
	var empty api.AgentAttempt
	if decodePilotJSON(data, &d) != nil {
		return empty, ErrUnverified
	}
	call, err := observationwire.DecodeNativeDesignCall(d.Request)
	if err != nil || !bytes.Equal(pilotJSON(call), []byte(pilotInput)) {
		return empty, ErrUnverified
	}
	fp, err := observationwire.NativeDesignFingerprint(call)
	if err != nil {
		return empty, ErrUnverified
	}
	want := pilotAttempt(e, fp)
	if !bytes.Equal(data, pilotJSON(api.AgentDispatch{Attempt: want, Request: call})) {
		return empty, ErrUnverified
	}
	return want, nil
}

func pilotLifetime(p PilotProcess) bc.UC01ManagedRoleLifetime {
	return bc.UC01ManagedRoleLifetime{ProcessLifetimeIdentity: fmt.Sprintf("%d/%d", p.PID, p.Lifetime), RoleArtifactIdentity: p.CodeHash}
}

func pilotQuestion(e PilotEnrollment, r PilotRoleEnrollment, m pilotMessage, connection, id string) bc.UC01ManagedMessageChallenge {
	a := pilotAttempt(e, "")
	return bc.UC01ManagedMessageChallenge{
		Sender: pilotLifetime(r.Process), Recipient: pilotLifetime(e.Broker),
		Direction: bc.UC01ManagedMessageDirectionToBroker, ChallengeId: id, MessageIdentity: m.MessageID,
		CanonicalFingerprint: Digest(m.Payload),
		Scope: bc.UC01ManagedMessageScope{InstallationGeneration: e.Generation, ProfileId: a.ProfileId,
			SessionId: m.Session, EndpointIdentity: r.Service, AcceptedConnectionIdentity: connection,
			Channel: r.Channel, Caller: a.Caller, Operation: a.Operation, AttemptId: a.AttemptId, PolicyRevision: "probe-only",
			Exchange: bc.EvidenceExchange{InvocationId: "invocation/" + e.Generation, RequestId: "request/" + e.Generation}},
	}
}

func pilotTestReply() api.DesignReply {
	return api.DesignReply{Outcome: api.UC01OutcomeUnavailable, Reason: "No-effect transport rehearsal"}
}

type pilotAnswer struct {
	Request bc.UC01ManagedMessageChallenge
	Reply   bc.UC01ManagedMessageChallenge
}

func pilotResponse(q bc.UC01ManagedMessageChallenge, id string) pilotAnswer {
	reply := q
	effect := "no-write/" + q.Scope.Exchange.InvocationId
	reply.Scope.ReplyEffectId = &effect
	reply.ChallengeId = id
	reply.MessageIdentity = "reply/" + q.MessageIdentity
	reply.Sender, reply.Recipient = q.Recipient, q.Sender
	reply.Direction = bc.UC01ManagedMessageDirectionFromBroker
	reply.CanonicalFingerprint = Digest(pilotJSON(pilotTestReply()))
	return pilotAnswer{q, reply}
}

func pilotReplyBody(a pilotAnswer) []byte {
	return pilotJSON(struct {
		Proof    pilotAnswer
		Response api.DesignReply
	}{a, pilotTestReply()})
}
