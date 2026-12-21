package verification_test

import (
	"context"
	"testing"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	gateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC15RecoverySlowObserver(t *testing.T) {
	// The blocked caller receives its own report late. A peer must still be
	// able to use the recovered records port before that caller is ready.
	first := agentAttempt("blocked", "syseng")
	retry := agentAttempt("peer", "syseng")
	retry.Caller.PrincipalId = "agent-2"
	p := storedPolicy(retry, true)
	reads := make(chan *bc.RecordSelection, 2)
	replies := make(chan *bc.ProjectRecordsResult, 2)
	replies <- nil
	replies <- &bc.ProjectRecordsResult{Policy: &p}
	owner, host, _, _ := ownerFor(t, first, nil, true)
	owner.Records = bc.ProjectRecordsPortPeer{Selection: reads, Records: replies}
	slow := make(chan contracts.AttemptReport)
	host.Report = slow
	done := make(chan error, 1)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() { done <- owner.HandleAttempt(ctx, host, agentDispatch(first), nil) }()
	assertPolicySelection(t, <-reads, first)
	other, reports := hostForAttempt(retry)
	deadline, stop := context.WithTimeout(ctx, time.Second)
	defer stop()
	if err := owner.HandleAttempt(deadline, other, agentDispatch(retry), nil); err != nil {
		t.Fatalf("report to unavailable observer blocked unrelated recovered attempt: %v", err)
	}
	assertPolicySelection(t, <-reads, retry)
	if r := <-reports; r.AttemptId != retry.AttemptId || r.Decision != "passed" {
		t.Fatalf("wrong retry report %+v", r)
	}
	if r := <-slow; r.AttemptId != first.AttemptId || r.Decision != "applicable approved workflow unresolved" {
		t.Fatalf("wrong outage report %+v", r)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestUC15RecoveryFreshEvidence(t *testing.T) {
	owner := &gateway.OperationGateway{}
	var old gateway.ProtectedEffect
	writes := 0
	for _, tc := range []struct {
		id, want           string
		available, allowed bool
	}{
		{"prior", "passed", true, true},
		{"outage", "applicable approved workflow unresolved", false, false},
		{"missing", "applicable approved workflow unresolved", false, false},
		{"offline", "unavailable tool: syseng", false, false},
		{"step", "forbidden at current step; required step: review", true, false},
		{"recovered", "passed", true, true},
	} {
		a := agentAttempt(tc.id, "syseng")
		p := storedPolicy(a, tc.allowed)
		result := &bc.ProjectRecordsResult{Policy: &p}
		if tc.id == "missing" {
			result.Policy = nil
		}
		fresh, host, reports, reads := ownerFor(t, a, result, tc.available)
		owner.Records, owner.BindAgentCall, owner.ToolAvailable = fresh.Records, fresh.BindAgentCall, fresh.ToolAvailable
		if tc.id == "outage" {
			owner.Records = bc.ProjectRecordsPortPeer{}
		}
		fence := scopedFence(func(ctx context.Context, observed contracts.AgentAttempt, use func(context.Context, bc.StoredAttemptPolicy) error) (bool, error) {
			return true, use(ctx, p)
		})
		effect := gateway.ProtectedEffect{Attempt: a, Permit: func(context.Context) bool { return true }, Apply: func(context.Context) error { writes++; return nil }}
		effects := []gateway.ProtectedEffect{effect}
		if tc.id == "prior" {
			old = effect
		} else {
			effects = append([]gateway.ProtectedEffect{old}, effects...)
		}
		before := writes
		if err := owner.HandleProtectedAttempt(t.Context(), host, agentDispatch(a), fence, effects); err != nil {
			t.Fatal(err)
		}
		r := <-reports
		if tc.id != "outage" {
			assertPolicySelection(t, <-reads, a)
		}
		if r.AttemptId != a.AttemptId || r.Decision != tc.want {
			t.Fatalf("%s got %+v", tc.id, r)
		}
		if tc.want == "passed" {
			if writes != before+1 || (tc.id == "recovered" && !equalStrings(r.EffectOutcomes, []string{"stale pass", "effect produced"})) {
				t.Fatalf("stale pass crossed attempts %+v", r)
			}
		} else if writes != before || len(r.EffectOutcomes) != 0 {
			t.Fatalf("blocked attempt had effects %+v", r)
		}
	}
}
