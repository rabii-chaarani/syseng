//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"context"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"testing"
	"time"
)

func TestN1MachLostReplyAcknowledgementCannotConfirm(t *testing.T) {
	pair := newN1MachTestPair(t)
	dispatch, attempt := pair.dispatchAttempt(t, "request-loss")
	if _, err := pair.clients[0].SendDispatch(context.Background(), dispatch); err != nil {
		t.Fatal(err)
	}
	if _, err := pair.endpoints[0].Receive(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	controller := &Controller{spec: pair.spec, peers: [2]Endpoint{pair.endpoints[0], pair.endpoints[1]}}
	q := pair.admissionRequest(attempt, "admit")
	replies := make(chan error, 1)
	go func() {
		_, err := pair.clients[0].AwaitReply(ctx)
		replies <- err
	}()
	if _, err := controller.prove(ctx, q, 0); err != nil {
		t.Fatal(err)
	}
	pair.clientWires[0].dropAck.Store(true)
	if _, err := pair.endpoints[0].Publish(ctx, sourcepublication.ReplyEffectID(q.Exchange.InvocationId), api.DesignReply{Reason: "reply whose acknowledgement is lost"}); err == nil {
		t.Fatal("lost recipient acknowledgement confirmed publication")
	}
	if err := <-replies; err == nil {
		t.Fatal("client returned without the broker's verified acknowledgement receipt")
	}
}

func TestN1MachPublishWithoutAdmissionIsRejected(t *testing.T) {
	pair := newN1MachTestPair(t)
	dispatch, _ := pair.dispatchAttempt(t, "request-unadmitted")
	if _, err := pair.clients[0].SendDispatch(context.Background(), dispatch); err != nil {
		t.Fatal(err)
	}
	if _, err := pair.endpoints[0].Receive(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := pair.endpoints[0].Publish(context.Background(), sourcepublication.ReplyEffectID("invocation/"+dispatch.Attempt.AttemptId), api.DesignReply{Reason: "must not publish"}); err == nil {
		t.Fatal("reply was sent without verified admission")
	}
}

func TestN1MachDroppedReplyCannotConfirm(t *testing.T) {
	pair := newN1MachTestPair(t)
	dispatch, attempt := pair.dispatchAttempt(t, "request-dropped-reply")
	if _, err := pair.clients[0].SendDispatch(context.Background(), dispatch); err != nil {
		t.Fatal(err)
	}
	if _, err := pair.endpoints[0].Receive(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	controller := &Controller{spec: pair.spec, peers: [2]Endpoint{pair.endpoints[0], pair.endpoints[1]}}
	replies := make(chan error, 1)
	go func() {
		_, err := pair.clients[0].AwaitReply(ctx)
		replies <- err
	}()
	q := pair.admissionRequest(attempt, "admit")
	if _, err := controller.prove(ctx, q, 0); err != nil {
		t.Fatal(err)
	}
	pair.serverWires[0].dropBroker.Store(true)
	if _, err := pair.endpoints[0].Publish(ctx, sourcepublication.ReplyEffectID(q.Exchange.InvocationId), api.DesignReply{Reason: "reply that never reached recipient"}); err == nil {
		t.Fatal("dropped reply was treated as acknowledged")
	}
	if err := <-replies; err == nil {
		t.Fatal("recipient reported a reply that was dropped in transit")
	}
}

func TestN1MachRejectsMismatchedIndependentAttempt(t *testing.T) {
	pair := newN1MachTestPair(t)
	dispatch, attempt := pair.dispatchAttempt(t, "request-dispatch")
	_, mismatched := pair.dispatchAttempt(t, "request-host")
	if _, err := pair.clients[0].SendDispatch(context.Background(), dispatch); err != nil {
		t.Fatal(err)
	}
	if _, err := pair.clients[1].SendAttempt(context.Background(), mismatched); err != nil {
		t.Fatal(err)
	}
	if _, err := pair.endpoints[0].Receive(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := pair.endpoints[1].Receive(context.Background()); err != nil {
		t.Fatal(err)
	}
	controller := &Controller{spec: pair.spec, peers: [2]Endpoint{pair.endpoints[0], pair.endpoints[1]}}
	if _, err := controller.prove(context.Background(), pair.admissionRequest(attempt, "admit"), 1); err == nil {
		t.Fatal("host lane accepted a challenge for the dispatch lane's different attempt")
	}
}

func TestN1MachHandlesTwoPreMessageRenewalRounds(t *testing.T) {
	pair := newN1MachTestPair(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	controller := &Controller{spec: pair.spec, peers: [2]Endpoint{pair.endpoints[0], pair.endpoints[1]}}
	for i := range pair.endpoints {
		pair.endpoints[i].accepted = false
		pair.clients[i].hello = false
	}
	var prior liveRoles
	for round := 0; round < 2; round++ {
		answers := [2]chan error{make(chan error, 1), make(chan error, 1)}
		for i, client := range pair.clients {
			go func(i int, client *N1MachClient) { answers[i] <- client.AnswerRenewal(ctx) }(i, client)
		}
		if round == 0 {
			for _, endpoint := range pair.endpoints {
				if err := endpoint.Accept(ctx); err != nil {
					t.Fatalf("initial endpoint hello failed: %v", err)
				}
			}
		}
		if err := controller.probeEnrollment(ctx, &prior); err != nil {
			t.Fatalf("renewal round %d failed: %v", round+1, err)
		}
		for i, answer := range answers {
			if err := <-answer; err != nil {
				t.Fatalf("lane %d renewal round %d failed: %v", i, round+1, err)
			}
		}
	}
}
