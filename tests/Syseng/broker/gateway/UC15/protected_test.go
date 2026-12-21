package verification_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	gateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC15ProtectedEffects(t *testing.T) {
	a := agentAttempt("operation", "syseng")
	p := storedPolicy(a, true)
	owner, host, reports, _ := ownerFor(t, a, &bc.ProjectRecordsResult{Policy: &p}, true)
	dir := t.TempDir()
	store, err := records.OpenPolicyStore(t.Context(), filepath.Join(dir, "policy.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	config := records.CurrentAttemptPolicyConfig{Caller: a.Caller, Operation: a.Operation, PolicyRevision: p.PolicyRevision, Workflow: p.Workflow, Step: p.Step, RequiredTool: p.RequiredTool, RequiredStep: p.RequiredStep, StepPermits: true}
	if err := store.InitializeCurrentPolicies(t.Context(), []records.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "result")
	var entered bool
	checks, writes := 0, 0
	fence := scopedFence(func(ctx context.Context, observed contracts.AgentAttempt, use func(context.Context, bc.StoredAttemptPolicy) error) (bool, error) {
		checks++
		if checks == 3 {
			config.Step = "review"
			config.PolicyRevision = "policy-2"
			if err := store.UpdateCurrentPolicy(ctx, config); err != nil {
				t.Fatal(err)
			}
		}
		entered = true
		defer func() { entered = false }()
		return store.WithCurrentPolicy(ctx, observed, use)
	})
	effect := gateway.ProtectedEffect{Attempt: a, Permit: func(context.Context) bool { return true }, Apply: func(context.Context) error {
		if !entered {
			t.Fatal("effect outside authority")
		}
		writes++
		return os.WriteFile(path, []byte("first"), 0600)
	}}
	denied := effect
	denied.EditID = "edit-1"
	denied.Permit = func(context.Context) bool { return false }
	other := effect
	other.Attempt.AttemptId = "other"
	if err := owner.HandleProtectedAttempt(context.Background(), host, agentDispatch(a), fence, []gateway.ProtectedEffect{effect, denied, effect, effect, other}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "first" {
		t.Fatalf("committed output %q, %v", data, err)
	}
	r := <-reports
	if r.Decision != "passed" || checks != 4 || writes != 1 || !equalStrings(r.EffectOutcomes, []string{"effect produced", "independent denial", "stale pass", "stale pass", "stale pass"}) {
		t.Fatalf("checks=%d writes=%d report=%+v", checks, writes, r)
	}
}

func TestUC15ProtectedUncertainEdit(t *testing.T) {
	owner := &gateway.OperationGateway{}
	uncertain := errors.New("edit outcome unknown")
	writes, reads := 0, 0
	for _, id := range []string{"original", "unresolved", "safe"} {
		a := agentAttempt(id, "syseng")
		p := storedPolicy(a, true)
		fresh, host, reports, _ := ownerFor(t, a, &bc.ProjectRecordsResult{Policy: &p}, true)
		owner.Records, owner.ToolAvailable, owner.BindAgentCall = fresh.Records, fresh.ToolAvailable, fresh.BindAgentCall
		fence := scopedFence(func(ctx context.Context, observed contracts.AgentAttempt, use func(context.Context, bc.StoredAttemptPolicy) error) (bool, error) {
			return true, use(ctx, p)
		})
		edit := gateway.ProtectedEffect{Attempt: a, EditID: "edit", Permit: func(context.Context) bool { return true }, Apply: func(context.Context) error {
			writes++
			if writes == 1 {
				return uncertain
			}
			return nil
		}, Reconcile: func(ctx context.Context, original contracts.AgentAttempt, editID string) (bool, error) {
			reads++
			if original.AttemptId != "original" || editID != "edit" {
				t.Fatal("incorrect settlement identity")
			}
			return id == "safe", nil
		}}
		err := owner.HandleProtectedAttempt(context.Background(), host, agentDispatch(a), fence, []gateway.ProtectedEffect{edit})
		report := <-reports
		if id == "original" {
			if !errors.Is(err, uncertain) || len(report.EffectOutcomes) != 0 {
				t.Fatalf("%v %+v", err, report)
			}
		} else if err != nil {
			t.Fatal(err)
		}
		if id == "unresolved" && (writes != 1 || !equalStrings(report.EffectOutcomes, []string{"independent denial"})) {
			t.Fatalf("retry before settlement %+v", report)
		}
		if id == "safe" && !equalStrings(report.EffectOutcomes, []string{"effect produced"}) {
			t.Fatalf("no retry after settlement %+v", report)
		}
	}
	if writes != 2 || reads != 2 {
		t.Fatalf("writes=%d reads=%d", writes, reads)
	}
}
