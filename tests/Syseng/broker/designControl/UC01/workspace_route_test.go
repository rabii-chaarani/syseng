package verification_test

import (
	"slices"
	"testing"

	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestWorkspaceDecisionRouting(t *testing.T) {
	points := []string{"Needs", "Use cases", "Requirements", "Verification cases", "Workflow order", "Model workflow state machine", "Architecture", "Interfaces", "Tech Stack proposal for Architecture", "Focused analysis case", "Completed verification cases", "Scenario agreement", "Final validation", "Planning Implementation", "Implementation"}
	if !slices.Equal(points, dc.WorkspacePoints()) {
		t.Fatal("unexpected decision order")
	}
	policy := api.ApprovalSettings{PolicyRevision: "current", AvailablePoints: points}
	check := dc.WorkspaceCheck{PolicyRevision: "current", WithinScope: true, Outcome: api.UC01OutcomeAccepted}
	for _, selection := range []api.ApprovalSelection{
		{Preset: "human"}, {Preset: "autonomous"}, {Preset: "custom", Points: []string{}}, {Preset: "custom", Points: []string{"Workflow order", "Final validation"}},
	} {
		policy.Selection = selection
		for i, name := range points {
			check.Point = name
			want := api.DecisionRouteAutomatic
			if selection.Preset == "human" || selection.Preset == "autonomous" && i < 2 || slices.Contains(selection.Points, name) {
				want = api.DecisionRouteHumanReview
			}
			if got := dc.RouteDecision(policy, check); got != want {
				t.Fatalf("%v %s got %s want %s", selection, name, got, want)
			}
			for _, outcome := range []api.UC01Outcome{"failed", "blocked", "question", "unavailable", "timedOut", "rejected", ""} {
				bad := check
				bad.Outcome = outcome
				if dc.RouteDecision(policy, bad) != api.DecisionRouteBlocked {
					t.Fatal("advanced without accepted checks", name, outcome)
				}
			}
		}
	}
	for _, mutate := range []func(*api.ApprovalSettings, *dc.WorkspaceCheck){
		func(p *api.ApprovalSettings, c *dc.WorkspaceCheck) { c.PolicyRevision = "old" },
		func(p *api.ApprovalSettings, c *dc.WorkspaceCheck) { c.WithinScope = false },
		func(p *api.ApprovalSettings, c *dc.WorkspaceCheck) { c.Point = "Behaviour" },
		func(p *api.ApprovalSettings, c *dc.WorkspaceCheck) { p.AvailablePoints = points[:13] },
		func(p *api.ApprovalSettings, c *dc.WorkspaceCheck) { p.Selection.Points = nil },
		func(p *api.ApprovalSettings, c *dc.WorkspaceCheck) { p.Selection.Points = []string{"Needs", "Needs"} },
		func(p *api.ApprovalSettings, c *dc.WorkspaceCheck) { p.Selection.Preset = "autonomous" },
		func(p *api.ApprovalSettings, c *dc.WorkspaceCheck) { p.PolicyRevision = ""; c.PolicyRevision = "" },
	} {
		p, c := policy, check
		mutate(&p, &c)
		if dc.RouteDecision(p, c) != api.DecisionRouteBlocked {
			t.Fatal("invalid route", p, c)
		}
	}
}
