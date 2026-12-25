//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"context"
	"crypto/rand"
	"encoding/json"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
	"testing"
	"time"
)

type n1MachReplyResult struct {
	reply N1MachReply
	err   error
}

type n1MachProofObservation struct {
	Type           string                         `json:"type"`
	ReplyChallenge bc.UC01ManagedMessageChallenge `json:"replyChallenge"`
}

type n1MachAwaitSession struct {
	pair       *n1MachTestPairType
	ctx        context.Context
	cancel     context.CancelFunc
	controller *Controller
	attempt    api.AgentAttempt
	admission  Request
	result     chan error
	finished   chan struct{}
}

func (s *n1MachAwaitSession) close() {
	s.cancel()
	<-s.finished
}

func beginN1MachReply(t *testing.T) *n1MachAwaitSession {
	t.Helper()
	pair := newN1MachTestPair(t)
	dispatch, attempt := pair.dispatchAttempt(t, "reply-binding")
	if _, err := pair.clients[0].SendDispatch(context.Background(), dispatch); err != nil {
		t.Fatal(err)
	}
	if _, err := pair.endpoints[0].Receive(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	controller := &Controller{spec: pair.spec, peers: [2]Endpoint{pair.endpoints[0], pair.endpoints[1]}}
	result := make(chan error, 1)
	finished := make(chan struct{})
	go func() {
		_, err := pair.clients[0].AwaitReply(ctx)
		result <- err
		close(finished)
	}()
	admission := pair.admissionRequest(attempt, "admit")
	if _, err := controller.prove(ctx, admission, 0); err != nil {
		cancel()
		<-finished
		t.Fatal(err)
	}
	return &n1MachAwaitSession{pair: pair, ctx: ctx, cancel: cancel, controller: controller,
		attempt: attempt, admission: admission, result: result, finished: finished}
}

func readN1MachProof(t *testing.T, wire *n1MachMemoryWire) n1MachProofObservation {
	t.Helper()
	select {
	case body := <-wire.proofBodies:
		var proof n1MachProofObservation
		if err := json.Unmarshal(body, &proof); err != nil {
			t.Fatal(err)
		}
		return proof
	case <-time.After(time.Second):
		t.Fatal("role did not send a signed admit proof frame")
		return n1MachProofObservation{}
	}
}

func n1TestReplyChallenge(pair *n1MachTestPairType, admission Request) bc.UC01ManagedMessageChallenge {
	endpoint := pair.endpoints[0]
	effect := sourcepublication.ReplyEffectID(admission.Exchange.InvocationId)
	return bc.UC01ManagedMessageChallenge{ChallengeId: "role-issued-reply-challenge", Direction: bc.UC01ManagedMessageDirectionFromBroker,
		Sender: n1MachBrokerLifetime(endpoint.brokerIdentity), Recipient: n1MachPeerLifetime(endpoint.base),
		Scope: bc.UC01ManagedMessageScope{InstallationGeneration: pair.spec.Installation, ProfileId: pair.spec.Profile,
			SessionId: endpoint.manifest, EndpointIdentity: endpoint.base.wire.pin.Service, AcceptedConnectionIdentity: endpoint.connection,
			Channel: endpoint.role.Channel, Caller: pair.spec.Caller, Exchange: admission.Exchange, Operation: observationwire.DesignOperation,
			AttemptId: endpoint.pending.attempt.AttemptId, PolicyRevision: pair.spec.State.PolicyRevision, ReplyEffectId: &effect}}
}

func signedN1MachReplyFrame(t *testing.T, pair *n1MachTestPairType, effectID string, proof bc.UC01ManagedMessageChallenge) []byte {
	t.Helper()
	endpoint := pair.endpoints[0]
	reply := api.DesignReply{Reason: "signed reply for binding test"}
	replyBytes, err := json.Marshal(reply)
	if err != nil {
		t.Fatal(err)
	}
	messageID := "reply/" + rand.Text()
	proof.MessageIdentity, proof.CanonicalFingerprint = messageID, Digest(replyBytes)
	body, err := json.Marshal(n1MachReplyBody{MessageID: messageID, SessionID: endpoint.manifest,
		AttemptID: endpoint.pending.attempt.AttemptId, RequestMessageID: endpoint.pending.received.MessageID,
		ConnectionID: endpoint.connection, EffectID: effectID, Reply: reply, Proof: proof})
	if err != nil {
		t.Fatal(err)
	}
	frame, err := marshalSignedFrame(n1MachBrokerFrame{Type: "reply", Body: body}, endpoint.brokerKey)
	if err != nil {
		t.Fatal(err)
	}
	return frame
}
