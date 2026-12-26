//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"context"
	"encoding/json"
	"fmt"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"reflect"
	"testing"
	"time"
)

func TestN1MachReplyRequiresVerifiedRecipientAcknowledgement(t *testing.T) {
	pair := newN1MachTestPair(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	controller := &Controller{spec: pair.spec, peers: [2]Endpoint{pair.endpoints[0], pair.endpoints[1]}}
	var prior [2]N1MachReceived
	for round := 0; round < 2; round++ {
		dispatch, attempt := pair.dispatchAttempt(t, fmt.Sprintf("request-%d", round+1))
		if _, err := pair.clients[0].SendDispatch(ctx, dispatch); err != nil {
			t.Fatal(err)
		}
		if _, err := pair.clients[1].SendAttempt(ctx, attempt); err != nil {
			t.Fatal(err)
		}
		var received [2]N1MachReceived
		for i := range received {
			var err error
			received[i], err = pair.endpoints[i].Receive(ctx)
			if err != nil {
				t.Fatal(err)
			}
		}
		if received[0].Dispatch == nil || received[1].Attempt == nil || received[0].MessageID == received[1].MessageID ||
			received[0].SessionID != received[1].SessionID || !reflect.DeepEqual(received[0].Dispatch.Attempt, *received[1].Attempt) ||
			received[0].Dispatch.Attempt.RequestFingerprint == nil || received[1].Attempt.RequestFingerprint == nil ||
			*received[0].Dispatch.Attempt.RequestFingerprint != *received[1].Attempt.RequestFingerprint ||
			round > 0 && (received[0].MessageID == prior[0].MessageID || received[1].MessageID == prior[1].MessageID ||
				received[0].Dispatch.Attempt.AttemptId == prior[0].Dispatch.Attempt.AttemptId) {
			t.Fatal("paired lane messages did not preserve distinct IDs with matching attempt, fingerprint, and session")
		}
		replies := [2]chan n1MachReplyResult{make(chan n1MachReplyResult, 1), make(chan n1MachReplyResult, 1)}
		for i, client := range pair.clients {
			go func(i int, client *N1MachClient) {
				reply, err := client.AwaitReply(ctx)
				replies[i] <- n1MachReplyResult{reply, err}
			}(i, client)
		}
		var replyChallengeIDs [2]string
		for i := range pair.endpoints {
			q := pair.admissionRequest(attempt, "admit")
			evidence, err := controller.prove(ctx, q, i)
			if err != nil || evidence.Received.MessageIdentity != pair.endpoints[i].pending.proof.MessageID ||
				evidence.Received.CanonicalLaneMessageDigest != pair.endpoints[i].pending.proof.MessageDigest ||
				evidence.Received.MessageIdentity == received[i].MessageID {
				t.Fatalf("admission did not preserve lane %d's fresh signed proof alongside its typed message: %#v %v", i, evidence.Received, err)
			}
			replyChallengeIDs[i] = readN1MachProof(t, pair.clientWires[i]).ReplyChallenge.ChallengeId
			if replyChallengeIDs[i] == "" {
				t.Fatalf("lane %d did not issue a reply challenge in the signed admit response", i)
			}
			q.Purpose = "preflight"
			q.Exchange = bc.EvidenceExchange{InvocationId: q.Interview.Exchange.InvocationId,
				RequestId: fmt.Sprintf("preflight/%d/%d", round, i)}
			evidence, err = controller.prove(ctx, q, i)
			if err != nil || evidence.Received.MessageIdentity != pair.endpoints[i].pending.proof.MessageID ||
				evidence.Received.CanonicalLaneMessageDigest != pair.endpoints[i].pending.proof.MessageDigest ||
				evidence.Received.MessageIdentity == received[i].MessageID {
				t.Fatalf("second request-bound challenge failed for lane %d: %#v %v", i, evidence.Received, err)
			}
			if readN1MachProof(t, pair.clientWires[i]).ReplyChallenge.ChallengeId != replyChallengeIDs[i] {
				t.Fatalf("lane %d replaced its role-issued reply challenge on a later owner request", i)
			}
		}
		// Publish only after both lane admissions and their follow-up proofs passed.
		effectID := sourcepublication.ReplyEffectID("invocation/" + attempt.AttemptId)
		var receipts [2]N1MachReplyReceipt
		for i := range pair.endpoints {
			var err error
			receipts[i], err = pair.endpoints[i].Publish(ctx, effectID, api.DesignReply{Reason: "typed test reply"})
			if err != nil {
				t.Fatalf("broker did not verify lane %d's recipient acknowledgement: %v", i, err)
			}
			result := <-replies[i]
			replyBytes, marshalErr := json.Marshal(result.reply.Reply)
			if result.err != nil || result.reply.EffectID != effectID || result.reply.Reply.Reason != "typed test reply" ||
				marshalErr != nil || receipts[i].PayloadDigest != Digest(replyBytes) || receipts[i].ReplyChallengeID != replyChallengeIDs[i] ||
				result.reply.Proof.ChallengeId != replyChallengeIDs[i] {
				t.Fatalf("lane %d reply was not returned after its matching acknowledgement: %#v %v", i, result.reply, result.err)
			}
		}
		if receipts[0].PayloadDigest == "" || receipts[0].PayloadDigest != receipts[1].PayloadDigest || receipts[0].ReplyDigest == receipts[1].ReplyDigest {
			t.Fatal("paired lanes did not acknowledge the same typed payload with distinct signed envelopes")
		}
		prior = received
	}
}
