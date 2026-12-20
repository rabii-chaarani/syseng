package main

import (
	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
	"testing"
)

func TestMissingRouteGuardsFirstConsumers(t *testing.T) {
	p := graphPlan{
		tasks: map[string]taskSummary{"DesignControl.check": {WorkItem: "DesignControl"}, "DesignControl.UC01": {WorkItem: "DesignControl"}},
		nodes: map[string]node{"Behavior.example.red": {ID: "Behavior.example.red", Kind: "red", Parent: "DesignControl.UC01"}},
		edges: map[[2]string]string{}, report: planReport{Reasons: map[string]string{}},
	}
	data := []byte(`{"traces":[{"kind":"action","model":"Action","occurrence":["System__designControl"],"path":"shared.go","symbol":"Correct"}],"actionBindings":[{"kind":"interpreted","occurrence":["System__designControl"],"table":{"path":"shared.go","symbol":"Wrong"}}]}`)
	requireSubtaskSuccess(t, p.traceCoverage(data))
	if len(p.report.Reasons) != 1 {
		t.Fatal("foreign symbol accepted")
	}
	for resolver := range p.report.Reasons {
		if p.edges[[2]string{"Behavior.example.red", resolver}] == "" {
			t.Fatal("no gate on first consumer")
		}
	}
}

func TestUnresolvedBehaviourRequiresTargetedEvidence(t *testing.T) {
	p := graphPlan{tasks: map[string]taskSummary{"A": {WorkItem: "Example"}}, nodes: map[string]node{}, edges: map[[2]string]string{}, report: planReport{Reasons: map[string]string{}}}
	requireSubtaskSuccess(t, p.behaviour(discovery.Obligation{ID: "x", Parent: "A", Unresolved: "missing approved procedure"}))
	if len(p.nodes) != 1 || len(p.edges) != 1 {
		t.Fatal("inconclusive scope was executable")
	}
	for id := range p.nodes {
		if p.edges[[2]string{"A", id}] == "" {
			t.Fatal("missing dependency")
		}
	}
}
