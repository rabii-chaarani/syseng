//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"encoding/json"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	"testing"
	"time"
)

func TestN1MachAdmitResponseCarriesReplyChallengeForOriginalExchange(t *testing.T) {
	session := beginN1MachReply(t)
	defer session.close()
	first := readN1MachProof(t, session.pair.clientWires[0])
	admission := session.admission
	if first.ReplyChallenge.ChallengeId == "" || first.ReplyChallenge.Scope.Exchange != admission.Exchange ||
		first.ReplyChallenge.Scope.ReplyEffectId == nil ||
		*first.ReplyChallenge.Scope.ReplyEffectId != sourcepublication.ReplyEffectID(admission.Exchange.InvocationId) ||
		first.ReplyChallenge.Scope.PolicyRevision != session.pair.spec.State.PolicyRevision {
		t.Fatal("signed admit response omitted the role-issued reply challenge bound to original admission")
	}
	challengeID := first.ReplyChallenge.ChallengeId
	for _, step := range []struct{ purpose, requestID string }{{"preflight", "preflight/new-request"}, {"inspect", "inspect/new-request"}} {
		q := admission
		q.Purpose = step.purpose
		q.Exchange = bc.EvidenceExchange{InvocationId: admission.Exchange.InvocationId, RequestId: step.requestID}
		if _, err := session.controller.prove(session.ctx, q, 0); err != nil {
			t.Fatal(err)
		}
		proof := readN1MachProof(t, session.pair.clientWires[0])
		if proof.ReplyChallenge.ChallengeId != challengeID || proof.ReplyChallenge.Scope.Exchange != admission.Exchange {
			t.Fatal("later owner request replaced the role-issued reply challenge's original admission exchange")
		}
	}
}

func TestN1MachRejectsReplyChallengeBindingBeforeAck(t *testing.T) {
	for _, mode := range []string{"effect", "policy", "challenge"} {
		t.Run(mode, func(t *testing.T) {
			session := beginN1MachReply(t)
			defer session.close()
			pair, admission := session.pair, session.admission
			captured := readN1MachProof(t, pair.clientWires[0]).ReplyChallenge
			if captured.ChallengeId == "" {
				captured = n1TestReplyChallenge(pair, admission)
			}
			effectID := sourcepublication.ReplyEffectID(admission.Exchange.InvocationId)
			if mode == "effect" {
				effectID += "/mismatch"
				captured.Scope.ReplyEffectId = &effectID
			}
			if mode == "policy" {
				captured.Scope.PolicyRevision += "/mismatch"
			}
			if mode == "challenge" {
				captured.ChallengeId += "/different"
			}
			frame := signedN1MachReplyFrame(t, pair, effectID, captured)
			if err := pair.serverWires[0].send(n1BrokerWire, frame); err != nil {
				t.Fatal(err)
			}
			select {
			case packet := <-pair.serverWires[0].incoming:
				var ack n1MachAck
				if json.Unmarshal(packet.data, &ack) == nil && ack.Type == "ack" {
					t.Fatalf("recipient signed an ACK before rejecting the mismatched %s", mode)
				}
				t.Fatal("unexpected role message while checking reply binding")
			case err := <-session.result:
				if err == nil {
					t.Fatalf("recipient accepted a mismatched %s", mode)
				}
			case <-time.After(time.Second):
				t.Fatal("reply binding check did not complete")
			}
		})
	}
}
