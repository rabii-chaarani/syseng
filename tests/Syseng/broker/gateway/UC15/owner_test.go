package verification_test

import (
	"context"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	gatewaycontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestUC15OwnerControl(t *testing.T) {
	t.Run("VC-UC15-01 passes only a matched attempt and preserves independent denial", func(t *testing.T) {
		observed := agentAttempt("attempt-1", "syseng", "fp-1")
		policy := storedPolicy(observed, true)
		conditions := attemptConditions(observed, policy, true)
		effects := modelvalue.List[gatewaycontracts.ProposedEffect]{
			proposedEffect(conditions, true),
			proposedEffect(conditions, false),
		}
		gateway, reports, selections := ownerFor(t, observed, &brokercontracts.ProjectRecordsResult{Policy: &policy}, true)
		if err := gateway.HandleAttempt(context.Background(), agentDispatch(observed), effects); err != nil {
			t.Fatal(err)
		}

		report := <-reports
		if report.AttemptId != observed.AttemptId || report.Decision != "passed" ||
			!equalStrings(report.EffectOutcomes, []string{"effect produced", "independent denial"}) {
			t.Fatalf("unexpected report: %#v", report)
		}
		assertPolicySelection(t, <-selections, observed)
	})

	t.Run("VC-UC15-02 blocks wrong routes and forbidden steps", func(t *testing.T) {
		for _, test := range []struct {
			name        string
			route       string
			stepPermits bool
			want        string
		}{
			{name: "wrong route", route: "shell", stepPermits: true, want: "wrong route; use tool: syseng"},
			{name: "wrong step", route: "syseng", stepPermits: false, want: "forbidden at current step; required step: review"},
			{name: "combined", route: "shell", stepPermits: false, want: "wrong route; use tool: syseng"},
		} {
			t.Run(test.name, func(t *testing.T) {
				observed := agentAttempt("attempt-2", test.route, "fp-2")
				policy := storedPolicy(observed, test.stepPermits)
				gateway, reports, selections := ownerFor(t, observed, &brokercontracts.ProjectRecordsResult{Policy: &policy}, true)
				if err := gateway.HandleAttempt(context.Background(), agentDispatch(observed),
					modelvalue.List[gatewaycontracts.ProposedEffect]{proposedEffect(attemptConditions(observed, policy, true), true)}); err != nil {
					t.Fatal(err)
				}

				report := <-reports
				if report.AttemptId != observed.AttemptId || report.Decision != test.want || len(report.EffectOutcomes) != 0 {
					t.Fatalf("unexpected report: %#v", report)
				}
				assertPolicySelection(t, <-selections, observed)
			})
		}
	})

	t.Run("VC-UC15-03 reports missing workflow and unavailable tool", func(t *testing.T) {
		t.Run("missing workflow", func(t *testing.T) {
			observed := agentAttempt("attempt-3", "syseng", "fp-3")
			blocker := "No stored workflow policy is available for this attempt."
			gateway, reports, selections := ownerFor(t, observed, &brokercontracts.ProjectRecordsResult{Blocker: &blocker}, true)
			if err := gateway.HandleAttempt(context.Background(), agentDispatch(observed),
				modelvalue.List[gatewaycontracts.ProposedEffect]{proposedEffect(attemptConditions(observed, storedPolicy(observed, true), true), true)}); err != nil {
				t.Fatal(err)
			}

			report := <-reports
			if report.Decision != "applicable approved workflow unresolved" || len(report.EffectOutcomes) != 0 {
				t.Fatalf("unexpected report: %#v", report)
			}
			assertPolicySelection(t, <-selections, observed)
		})

		t.Run("unavailable tool", func(t *testing.T) {
			observed := agentAttempt("attempt-4", "syseng", "fp-4")
			policy := storedPolicy(observed, true)
			gateway, reports, selections := ownerFor(t, observed, &brokercontracts.ProjectRecordsResult{Policy: &policy}, false)
			if err := gateway.HandleAttempt(context.Background(), agentDispatch(observed),
				modelvalue.List[gatewaycontracts.ProposedEffect]{proposedEffect(attemptConditions(observed, policy, false), true)}); err != nil {
				t.Fatal(err)
			}

			report := <-reports
			if report.Decision != "unavailable tool: syseng" || len(report.EffectOutcomes) != 0 {
				t.Fatalf("unexpected report: %#v", report)
			}
			assertPolicySelection(t, <-selections, observed)
		})
	})

	t.Run("VC-UC15-04 retries use their own current policy and cannot reuse an earlier pass", func(t *testing.T) {
		first := agentAttempt("attempt-5", "syseng", "fp-5")
		firstPolicy := storedPolicy(first, false)
		firstGateway, firstReports, firstSelections := ownerFor(t, first, &brokercontracts.ProjectRecordsResult{Policy: &firstPolicy}, true)
		if err := firstGateway.HandleAttempt(context.Background(), agentDispatch(first), modelvalue.List[gatewaycontracts.ProposedEffect]{}); err != nil {
			t.Fatal(err)
		}
		if report := <-firstReports; report.Decision != "forbidden at current step; required step: review" {
			t.Fatalf("first attempt was not blocked: %#v", report)
		}
		assertPolicySelection(t, <-firstSelections, first)

		retry := agentAttempt("attempt-6", "syseng", "fp-5")
		retryPolicy := storedPolicy(retry, true)
		stale := attemptConditions(first, firstPolicy, true)
		current := attemptConditions(retry, retryPolicy, true)
		retryGateway, retryReports, retrySelections := ownerFor(t, retry, &brokercontracts.ProjectRecordsResult{Policy: &retryPolicy}, true)
		if err := retryGateway.HandleAttempt(context.Background(), agentDispatch(retry), modelvalue.List[gatewaycontracts.ProposedEffect]{
			proposedEffect(stale, true), proposedEffect(current, true),
		}); err != nil {
			t.Fatal(err)
		}

		report := <-retryReports
		if report.AttemptId != retry.AttemptId || report.Decision != "passed" ||
			!equalStrings(report.EffectOutcomes, []string{"stale pass", "effect produced"}) {
			t.Fatalf("retry reused prior conditions or lost its reply: %#v", report)
		}
		assertPolicySelection(t, <-retrySelections, retry)
	})

	t.Run("VC-UC15-01 mismatched host evidence cannot authorize effects", func(t *testing.T) {
		dispatchAttempt := agentAttempt("attempt-7", "syseng", "fp-7")
		observed := agentAttempt("attempt-7", "syseng", "other-fingerprint")
		gateway, reports, selections := ownerFor(t, observed, nil, true)
		conditions := attemptConditions(dispatchAttempt, storedPolicy(dispatchAttempt, true), true)
		if err := gateway.HandleAttempt(context.Background(), agentDispatch(dispatchAttempt),
			modelvalue.List[gatewaycontracts.ProposedEffect]{proposedEffect(conditions, true)}); err != nil {
			t.Fatal(err)
		}

		report := <-reports
		if report.AttemptId != observed.AttemptId || report.Decision != "applicable approved workflow unresolved" || len(report.EffectOutcomes) != 0 {
			t.Fatalf("mismatched evidence passed or was misattributed: %#v", report)
		}
		select {
		case selection := <-selections:
			t.Fatalf("mismatched attempt read policy: %#v", selection)
		default:
		}
	})
}

func ownerFor(t *testing.T, observed contracts.AgentAttempt, result *brokercontracts.ProjectRecordsResult, available bool) (
	*operationgateway.OperationGateway,
	<-chan contracts.AttemptReport,
	<-chan *brokercontracts.RecordSelection,
) {
	t.Helper()
	observations := make(chan contracts.AgentAttempt, 1)
	observations <- observed
	close(observations)
	reports := make(chan contracts.AttemptReport, 1)
	selections := make(chan *brokercontracts.RecordSelection, 1)
	records := make(chan *brokercontracts.ProjectRecordsResult, 1)
	if result != nil {
		records <- result
	}
	return &operationgateway.OperationGateway{
		HostObservations: contracts.HostObservationPort{Observed: observations, Report: reports},
		Records:          brokercontracts.ProjectRecordsPortPeer{Selection: selections, Records: records},
		ToolAvailable: func(_ context.Context, tool string) (bool, error) {
			return available && tool == "syseng", nil
		},
	}, reports, selections
}

func agentAttempt(id, route, fingerprint string) contracts.AgentAttempt {
	return contracts.AgentAttempt{
		Caller:             contracts.AuthenticatedCaller{PrincipalId: "agent-1", ProjectId: "project-1", Role: contracts.CallerRoleAgent},
		ProfileId:          "claude-code",
		AttemptId:          id,
		Operation:          "syseng_validate_drafts",
		ActualRoute:        route,
		RequestFingerprint: &fingerprint,
	}
}

func agentDispatch(attempt contracts.AgentAttempt) contracts.AgentDispatch {
	return contracts.AgentDispatch{
		Attempt: attempt,
		Request: contracts.ValidateDrafts{ExaminationId: "exam-1", Drafts: modelvalue.Nonempty[string]{"model/system_model.sysml"}},
	}
}

func storedPolicy(attempt contracts.AgentAttempt, stepPermits bool) brokercontracts.StoredAttemptPolicy {
	return brokercontracts.StoredAttemptPolicy{
		ProjectId:      attempt.Caller.ProjectId,
		AttemptId:      attempt.AttemptId,
		Operation:      attempt.Operation,
		PolicyRevision: "policy-1",
		Workflow:       "approved-workflow",
		Step:           "draft",
		RequiredTool:   "syseng",
		RequiredStep:   "review",
		StepPermits:    stepPermits,
	}
}

func attemptConditions(attempt contracts.AgentAttempt, policy brokercontracts.StoredAttemptPolicy, toolAvailable bool) gatewaycontracts.AttemptConditions {
	return gatewaycontracts.AttemptConditions{
		AttemptId:     attempt.AttemptId,
		Operation:     attempt.Operation,
		Workflow:      policy.Workflow,
		Step:          policy.Step,
		Route:         attempt.ActualRoute,
		RequiredTool:  policy.RequiredTool,
		RequiredStep:  policy.RequiredStep,
		ToolAvailable: toolAvailable,
		StepPermits:   policy.StepPermits,
	}
}

func proposedEffect(current gatewaycontracts.AttemptConditions, independentRulesPermit bool) gatewaycontracts.ProposedEffect {
	return gatewaycontracts.ProposedEffect{Current: current, IndependentRulesPermit: independentRulesPermit}
}

func assertPolicySelection(t *testing.T, selection *brokercontracts.RecordSelection, attempt contracts.AgentAttempt) {
	t.Helper()
	if selection == nil || selection.Attempt == nil || selection.Caller != attempt.Caller ||
		selection.Attempt.AttemptId != attempt.AttemptId || selection.Attempt.Operation != attempt.Operation {
		t.Fatalf("policy read was not bound to the observed attempt: %#v", selection)
	}
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
