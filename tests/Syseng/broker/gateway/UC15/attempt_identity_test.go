package verification_test

import (
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	gc "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC15RejectsIncompleteAttempt(t *testing.T) {
	for name, change := range map[string]func(*contracts.AgentAttempt){
		"principal": func(a *contracts.AgentAttempt) { a.Caller.PrincipalId = "" },
		"project":   func(a *contracts.AgentAttempt) { a.Caller.ProjectId = " \t" },
		"profile":   func(a *contracts.AgentAttempt) { a.ProfileId = " " },
		"attempt":   func(a *contracts.AgentAttempt) { a.AttemptId = " " },
		"route":     func(a *contracts.AgentAttempt) { a.ActualRoute = " " },
	} {
		t.Run(name, func(t *testing.T) {
			a := agentAttempt("observed", "syseng")
			change(&a)
			policy := storedPolicy(a, true)
			owner, host, reports, reads := ownerFor(t, a, &bc.ProjectRecordsResult{Policy: &policy}, true)
			if err := owner.HandleAttempt(t.Context(), host, agentDispatch(a), nil); err != nil {
				t.Fatal(err)
			}
			if report := <-reports; report.Decision == "passed" || len(reads) != 0 || len(report.EffectOutcomes) != 0 {
				t.Fatalf("incomplete attempt read %d policies, report %+v", len(reads), report)
			}
		})
	}
}

func TestUC15RejectsIncompletePolicy(t *testing.T) {
	for name, change := range map[string]func(*bc.StoredAttemptPolicy){
		"workflow":      func(p *bc.StoredAttemptPolicy) { p.Workflow = " " },
		"revision":      func(p *bc.StoredAttemptPolicy) { p.PolicyRevision = " " },
		"step":          func(p *bc.StoredAttemptPolicy) { p.Step = " " },
		"required step": func(p *bc.StoredAttemptPolicy) { p.RequiredStep = " " },
	} {
		t.Run(name, func(t *testing.T) {
			a := agentAttempt("policy", "syseng")
			p := storedPolicy(a, true)
			change(&p)
			owner, host, reports, _ := ownerFor(t, a, &bc.ProjectRecordsResult{Policy: &p}, true)
			effect := proposedEffect(attemptConditions(a, p, true), true)
			if err := owner.HandleAttempt(t.Context(), host, agentDispatch(a), []gc.ProposedEffect{effect}); err != nil {
				t.Fatal(err)
			}
			if report := <-reports; report.Decision != "applicable approved workflow unresolved" || len(report.EffectOutcomes) != 0 {
				t.Fatalf("incomplete policy admitted: %+v", report)
			}
		})
	}
}

func TestUC15NoTrustedObservation(t *testing.T) {
	a := agentAttempt("unobserved", "syseng")
	owner, host, reports, reads := ownerFor(t, a, nil, true)
	host.Observed = nil
	if err := owner.HandleAttempt(t.Context(), host, agentDispatch(a), nil); err == nil || len(reports) != 0 || len(reads) != 0 {
		t.Fatalf("missing observation: err %v, reports %d, reads %d", err, len(reports), len(reads))
	}
}
