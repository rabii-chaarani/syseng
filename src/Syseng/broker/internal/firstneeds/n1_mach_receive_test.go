//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"context"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
	"reflect"
	"testing"
	"time"
)

func TestN1MachReceivesIndependentTypedLaneMessages(t *testing.T) {
	pair := newN1MachTestPair(t)
	dispatch, attempt := pair.dispatchAttempt(t, "request-1")

	if _, err := pair.clients[0].SendDispatch(context.Background(), dispatch); err != nil {
		t.Fatal(err)
	}
	if _, err := pair.clients[1].SendAttempt(context.Background(), attempt); err != nil {
		t.Fatal(err)
	}

	gotDispatch, err := pair.endpoints[0].Receive(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	gotAttempt, err := pair.endpoints[1].Receive(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if gotDispatch.Dispatch == nil || gotDispatch.Attempt != nil || gotAttempt.Attempt == nil || gotAttempt.Dispatch != nil {
		t.Fatal("Mach lane did not preserve its distinct typed message")
	}
	if gotDispatch.MessageID == gotAttempt.MessageID || gotDispatch.SessionID != gotAttempt.SessionID ||
		!reflect.DeepEqual(gotDispatch.Dispatch.Attempt, *gotAttempt.Attempt) ||
		gotDispatch.Dispatch.Attempt.RequestFingerprint == nil || gotAttempt.Attempt.RequestFingerprint == nil ||
		*gotDispatch.Dispatch.Attempt.RequestFingerprint != *gotAttempt.Attempt.RequestFingerprint ||
		!observationwire.MatchesSession(gotDispatch.SessionID, gotDispatch.Dispatch.Attempt.AttemptId) {
		t.Fatal("independent lane messages were not bound to the same session and attempt")
	}
}

func TestN1MachHelloCompletesBeforeTypedInput(t *testing.T) {
	pair := newN1MachTestPair(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for i := range pair.endpoints {
		pair.endpoints[i].accepted = false
		pair.clients[i].hello = false
		if pair.endpoints[i].Active() {
			t.Fatal("unaccepted endpoint reported active")
		}
		result := make(chan error, 1)
		go func(client *N1MachClient) { result <- client.Hello(ctx) }(pair.clients[i])
		if err := pair.endpoints[i].Accept(ctx); err != nil {
			t.Fatalf("lane %d endpoint did not accept the installed peer: %v", i, err)
		}
		if err := <-result; err != nil {
			t.Fatalf("lane %d client hello failed: %v", i, err)
		}
		if !pair.endpoints[i].Active() {
			t.Fatalf("lane %d accepted endpoint did not report active", i)
		}
	}
	dispatch, attempt := pair.dispatchAttempt(t, "request-after-hello")
	if _, err := pair.clients[0].SendDispatch(ctx, dispatch); err != nil {
		t.Fatal(err)
	}
	if _, err := pair.clients[1].SendAttempt(ctx, attempt); err != nil {
		t.Fatal(err)
	}
	for i := range pair.endpoints {
		if _, err := pair.endpoints[i].Receive(ctx); err != nil {
			t.Fatalf("lane %d did not receive after hello: %v", i, err)
		}
	}
}

func TestN1MachIdleReceiveWaitsForCallerContext(t *testing.T) {
	pair := newN1MachTestPair(t)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	started := time.Now()
	if _, err := pair.endpoints[0].Receive(ctx); err == nil {
		t.Fatal("idle lane returned without a message or caller cancellation")
	}
	if time.Since(started) > time.Second {
		t.Fatal("idle lane exceeded its caller context")
	}
}

func TestN1MachFreshProofsKeepTheirOwnSignedMessageIdentity(t *testing.T) {
	pair := newN1MachTestPair(t)
	dispatch, attempt := pair.dispatchAttempt(t, "request-continuity")
	sent, err := pair.clients[0].SendDispatch(context.Background(), dispatch)
	if err != nil {
		t.Fatal(err)
	}
	original, err := pair.endpoints[0].Receive(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	controller := &Controller{spec: pair.spec, peers: [2]Endpoint{pair.endpoints[0], pair.endpoints[1]}}
	finished := make(chan struct{})
	go func() {
		_, _ = pair.clients[0].AwaitReply(ctx)
		close(finished)
	}()
	defer func() {
		cancel()
		<-finished
	}()
	q := pair.admissionRequest(attempt, "admit")
	first, err := controller.prove(ctx, q, 0)
	if err != nil || first.Enrollment.SessionId != Digest(pair.spec.Bytes()) ||
		first.Received.AcceptedSessionIdentity != first.Enrollment.ConnectionIdentity {
		t.Fatalf("first proof lost the manifest-bound enrollment or accepted connection: %v", err)
	}
	q.Purpose = "preflight"
	q.Exchange = bc.EvidenceExchange{InvocationId: q.Interview.Exchange.InvocationId, RequestId: "preflight/continuity"}
	second, err := controller.prove(ctx, q, 0)
	if err != nil {
		t.Fatal(err)
	}
	if first.Received.MessageIdentity == second.Received.MessageIdentity ||
		first.Received.CanonicalLaneMessageDigest == second.Received.CanonicalLaneMessageDigest {
		t.Fatal("fresh one-use proofs reused one received lane message identity")
	}
	if sent.MessageID != original.MessageID || sent.MessageDigest != original.MessageDigest ||
		pair.endpoints[0].pending.received.MessageID != original.MessageID || pair.endpoints[0].pending.received.MessageDigest != original.MessageDigest {
		t.Fatal("the original typed dispatch identity or digest was replaced by its challenge proof")
	}
}
