//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

type n1TestLane struct {
	input        first.N1MachReceived
	wait, signal chan struct{}
	bad          bool
	writes       int
}

func (p *n1TestLane) Receive(ctx context.Context) (first.N1MachReceived, error) {
	if p.signal != nil {
		close(p.signal)
	}
	if p.wait != nil {
		select {
		case <-p.wait:
		case <-ctx.Done():
			return first.N1MachReceived{}, ctx.Err()
		}
	}
	return p.input, nil
}

func (p *n1TestLane) Publish(ctx context.Context, effect string, r api.DesignReply) (first.N1MachReplyReceipt, error) {
	p.writes++
	if p.bad {
		return first.N1MachReplyReceipt{}, nil
	}
	a := p.input.Attempt
	if a == nil {
		a = &p.input.Dispatch.Attempt
	}
	body, err := json.Marshal(r)
	if err != nil {
		return first.N1MachReplyReceipt{}, err
	}
	return first.N1MachReplyReceipt{SessionID: p.input.SessionID, AttemptID: a.AttemptId, EffectID: effect, MessageID: "reply-" + p.input.MessageID, AckMessageID: "ack-" + p.input.MessageID, ReplyDigest: "envelope-" + p.input.MessageID, PayloadDigest: first.Digest(body)}, ctx.Err()
}

func TestN1PairedReply(t *testing.T) {
	for _, mode := range []string{"host-first", "adapter-first", "lost-ack", "duplicate-message", "other-attempt", "other-session", "wrong-fingerprint", "cancelled"} {
		t.Run(mode, func(t *testing.T) { testN1Pair(t, mode) })
	}
}

func testN1Pair(t *testing.T, mode string) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	caller := api.AuthenticatedCaller{PrincipalId: "codex", Role: api.CallerRoleAgent, ProjectId: "codebaseGraph"}
	scope := CodexAttemptSession{Caller: caller, ProfileID: "syseng-codebasegraph", SessionID: "manifest"}
	routes := &CodexAttemptRoutes{lifetime: ctx, scope: scope, slots: make(map[string]*codexAttemptSlot)}
	id, err := observationwire.ScopeSessionRequestID(scope.SessionID, "1")
	if err != nil {
		t.Fatal(err)
	}
	call, err := observationwire.DecodeOpeningDesignCall([]byte(`{"problemInput":{"text":"Identify code and tests."}}`))
	if err != nil {
		t.Fatal(err)
	}
	fp, err := observationwire.NativeDesignFingerprint(call)
	if err != nil {
		t.Fatal(err)
	}
	a := api.AgentAttempt{Caller: caller, ProfileId: scope.ProfileID, AttemptId: id, Operation: "syseng_design", ActualRoute: "syseng_design", RequestFingerprint: &fp}
	d := api.AgentDispatch{Attempt: a, Request: call}
	adapter := &n1TestLane{input: first.N1MachReceived{Channel: bc.UC01ManagedChannelAgentDispatch, SessionID: scope.SessionID, MessageID: "d", MessageDigest: "digest-d", Dispatch: &d}}
	host := &n1TestLane{input: first.N1MachReceived{Channel: bc.UC01ManagedChannelHostObservation, SessionID: scope.SessionID, MessageID: "h", MessageDigest: "digest-h", Attempt: &a}}
	order := make(chan struct{})
	switch mode {
	case "host-first":
		host.signal = order
		adapter.wait = order
	case "adapter-first":
		adapter.signal = order
		host.wait = order
	case "lost-ack":
		host.bad = true
	case "duplicate-message":
		host.input.MessageID = "d"
	case "other-attempt":
		a.AttemptId, _ = observationwire.ScopeSessionRequestID(scope.SessionID, "2")
	case "other-session":
		host.input.SessionID = "different"
	case "wrong-fingerprint":
		a.RequestFingerprint = new(string)
	case "cancelled":
		cancel()
	}
	lanes := n1Lanes{adapter, host}
	invoked := 0
	dispatch := func(d api.AgentDispatch, observed api.AgentAttempt) error {
		invoked++
		payload, _ := json.Marshal(api.DesignReply{Outcome: api.UC01OutcomeQuestion, Reason: "awaiting an engineer response"})
		return lanes.publish(ctx, scope.SessionID, d.Attempt.AttemptId, "publishReply:test", payload)
	}
	err = lanes.pair(ctx, routes, dispatch)
	if mode == "host-first" || mode == "adapter-first" {
		if err != nil || invoked != 1 || host.writes != 1 || adapter.writes != 1 {
			t.Fatal("pair did not settle", err)
		}
		host.signal, adapter.signal = nil, nil
		if lanes.pair(ctx, routes, dispatch) == nil || invoked != 1 {
			t.Fatal("admitted duplicate")
		}
	} else if err == nil || (mode != "lost-ack" && invoked != 0) || (mode == "lost-ack" && invoked != 1) {
		t.Fatal("wrong disposition", err, invoked)
	}
}

func TestN1ConfirmedDesignWriter(t *testing.T) {
	for _, mode := range []string{"ok", "lost", "cancelled", "other-effect"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			writes := 0
			w := nativeSourceWriter{peer: ctx, invocationID: "one", attemptID: "a", deliverDesign: func(_ context.Context, effectID string, raw []byte) error {
				writes++
				if effectID != "publishReply:one" || string(raw) != "exact" {
					t.Fatal("changed publication")
				}
				if mode == "lost" {
					return first.ErrUnverified
				}
				return nil
			}}
			if mode == "cancelled" {
				cancel()
			}
			effect := "publishReply:one"
			if mode == "other-effect" {
				effect = "publishReply:other"
			}
			err := w.writeDesign(ctx, effect, []byte("exact"))
			if (err == nil) != (mode == "ok") || w.confirmed != (mode == "ok") || w.attempted != (mode == "ok" || mode == "lost") {
				t.Fatalf("unexpected disposition %v", err)
			}
			if w.attempted && w.writeDesign(ctx, effect, []byte("exact")) == nil {
				t.Fatal("repeated publication")
			}
			if writes > 1 {
				t.Fatal("replayed delivery")
			}
		})
	}
}
