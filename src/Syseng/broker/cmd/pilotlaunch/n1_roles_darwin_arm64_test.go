//go:build syseng_codebasegraph && cgo

package main

import (
	"context"
	"testing"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

type recipient struct {
	reply first.N1MachReply
	sent  int
}

func (r *recipient) SendAttempt(_ context.Context, a api.AgentAttempt) (first.N1MachReceived, error) {
	r.sent++
	return first.N1MachReceived{Attempt: &a}, nil
}
func (r *recipient) SendDispatch(_ context.Context, d api.AgentDispatch) (first.N1MachReceived, error) {
	r.sent++
	return first.N1MachReceived{Dispatch: &d}, nil
}
func (r *recipient) AwaitReply(context.Context) (first.N1MachReply, error) { return r.reply, nil }

func TestN1RoleReplyBinding(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_NATIVE_DESIGN", "1")
	t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "1")
	var spec first.InstallSpec
	spec.Caller = api.AuthenticatedCaller{Role: api.CallerRoleAgent, ProjectId: "codebaseGraph", PrincipalId: "codex"}
	spec.Profile = "syseng-codebasegraph"
	call, e := observationwire.DecodeOpeningDesignCall([]byte(`{"problemInput":{"text":"Identify evidence"}}`))
	if e != nil {
		t.Fatal(e)
	}
	d, err := n1Dispatch(spec, int64(1), call)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"ok", "session", "attempt", "effect", "cancelled"} {
		ctx, cancel := context.WithCancel(t.Context())
		r := &recipient{reply: first.N1MachReply{MessageID: "message", AttemptID: d.Attempt.AttemptId, SessionID: first.Digest(spec.Bytes()), EffectID: "publishReply:test", Reply: api.DesignReply{Outcome: api.UC01OutcomeQuestion, Reason: "checked"}}}
		r.reply.Proof.Scope.Exchange.InvocationId = "test"
		switch mode {
		case "session":
			r.reply.SessionID = "stale"
		case "attempt":
			r.reply.AttemptID = "other"
		case "effect":
			r.reply.EffectID = "other"
		case "cancelled":
			cancel()
		}
		got, err := n1AdapterCall(ctx, r, spec, int64(1), call)
		observeErr := n1HostCall(ctx, r, spec, d.Attempt)
		cancel()
		if (err == nil) != (mode == "ok") || (observeErr == nil) != (mode == "ok") || (got != nil) != (mode == "ok") || (mode == "cancelled" && r.sent != 0) {
			t.Fatalf("mode %s: %v, %v", mode, err, observeErr)
		}
	}
}

func TestN1RoleRejectsUninstalledLaunch(t *testing.T) {
	var l pr.N1Launch
	if _, err := l.InstalledRoot(); err == nil {
		t.Fatal("ambient root accepted")
	}
}
