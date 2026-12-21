package verification_test

import (
	"context"
	"testing"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	gateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC15ProtectedInFlightEdit(t *testing.T) {
	first := agentAttempt("first", "syseng")
	second := agentAttempt("concurrent", "syseng")
	replies := make(chan *bc.ProjectRecordsResult, 2)
	for _, a := range []contracts.AgentAttempt{first, second} {
		p := storedPolicy(a, true)
		replies <- &bc.ProjectRecordsResult{Policy: &p}
	}
	owner, host, reports, _ := ownerFor(t, first, nil, true)
	owner.Records = bc.ProjectRecordsPortPeer{Selection: make(chan *bc.RecordSelection, 2), Records: replies}
	fence := scopedFence(func(ctx context.Context, a contracts.AgentAttempt, use func(context.Context, bc.StoredAttemptPolicy) error) (bool, error) {
		return true, use(ctx, storedPolicy(a, true))
	})
	entered, release := make(chan struct{}), make(chan struct{})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	effect := gateway.ProtectedEffect{Attempt: first, EditID: "edit", Permit: func(context.Context) bool { return true }, Apply: func(ctx context.Context) error {
		close(entered)
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}}
	done := make(chan error, 1)
	go func() {
		done <- owner.HandleProtectedAttempt(ctx, host, agentDispatch(first), fence, []gateway.ProtectedEffect{effect})
	}()
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	peer, other := hostForAttempt(second)
	retry := gateway.ProtectedEffect{Attempt: second, EditID: "edit", Permit: effect.Permit, Apply: func(context.Context) error { t.Fatal("duplicate entry"); return nil }, Reconcile: func(context.Context, contracts.AgentAttempt, string) (bool, error) {
		t.Fatal("in-flight edit appeared uncertain")
		return false, nil
	}}
	if err := owner.HandleProtectedAttempt(ctx, peer, agentDispatch(second), fence, []gateway.ProtectedEffect{retry}); err != nil {
		t.Fatal(err)
	}
	if r := <-other; !equalStrings(r.EffectOutcomes, []string{"independent denial"}) {
		t.Fatalf("concurrent attempt %+v", r)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if r := <-reports; !equalStrings(r.EffectOutcomes, []string{"effect produced"}) {
		t.Fatalf("first attempt %+v", r)
	}
}
