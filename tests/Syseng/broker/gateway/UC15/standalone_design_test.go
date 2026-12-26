package verification_test

import (
	"context"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"testing"
)

func TestStandaloneDesignPolicyFence(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_STANDALONE_DESIGN", "1")
	t.Setenv("SYSENG_ENABLE_NATIVE_DESIGN", "1")
	t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "")
	g, d, policy, _ := designGate(t)
	p, _, e := g.AdmitDesignPublication(t.Context(), d.Attempt, d, designInvocation)
	if e != nil || p == nil {
		t.Fatal(e)
	}
	fence := scopedFence(func(ctx context.Context, a api.AgentAttempt, use func(context.Context, bc.StoredAttemptPolicy) error) (bool, error) {
		return true, use(ctx, policy)
	})
	used := 0
	effect := func(ctx context.Context) error { used++; return nil }
	if err := p.StandaloneEffect(t.Context(), fence, effect); err != nil || used != 1 {
		t.Fatal("current authority", err)
	}
	policy.PolicyRevision += "changed"
	if err := p.StandaloneEffect(t.Context(), fence, effect); err == nil || used != 1 {
		t.Fatal("stale authority")
	}
}
