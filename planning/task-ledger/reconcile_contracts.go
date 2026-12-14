package main

import (
	"fmt"
	"strings"

	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
)

// These are the characterised gaps from the controlled owner and integration
// checks. A missing contract blocks the Red that needs it, never the Red for
// the behaviour that is intentionally absent.
func (p *graphPlan) scenarioBehaviours() error {
	const parent = "DesignControl.UC01"
	if _, ok := p.tasks[parent]; !ok {
		return nil
	}
	const prefix = "Behaviour.DesignControl.UC01."
	const source = "DesignControl.UC01.workingDraftSource"
	const early = "VC-UC01-09"
	ready := p.resolve(parent, "approved deployment", "Provide the approved protected engineer profile, authenticated operation and independently observed simulator entry boundary.", "DesignControl.UC01.earlySimulationIngress")
	terms := p.resolve(parent, "independent expectations", "Establish an approved issuer trigger, independently specified expectations and a distinct protected preflight exchange.", source, ready)
	cases := []struct {
		name, criterion, vc string
		needs               []string
	}{
		{"validateDraft", "Register the committed draft and independently correlate validation and readback.", "VC-UC01-05", []string{source}},
		{"issueOffer", "Compare and issue the validated exact pending offer once. Read it back over the read-only route.", "VC-UC01-05", []string{prefix + "validateDraft", terms}},
		{"readAgreement", "Persist explicit assent for the exact offer and read current agreement authority. Reject a stage vote alone.", "VC-UC01-06", []string{prefix + "issueOffer", "LocalBroker.port.engineerDecisions.scenarioDecision"}},
		{"observeIntent", "Observe the authenticated explicit intent for the exact target and reject stale authority.", early, []string{ready}},
		{"selectScenario", "Select one current agreed scenario or report the precise blocker without execution.", early, []string{prefix + "readAgreement", prefix + "observeIntent"}},
		{"admitExecution", "Arbitrate revocation against one admitted execution and prohibit replay.", early, []string{prefix + "selectScenario"}},
		{"executeAndObserve", "Bind launchScenario and observeTerminal to the same admitted occurrence and report missing observations without replay.", early, []string{prefix + "admitExecution"}},
	}
	for _, item := range cases {
		o := discovery.Obligation{ID: prefix + item.name, Parent: parent, Owner: "DesignControl", Outcome: item.criterion, Cases: []string{item.vc}, Prerequisites: item.needs}
		if err := p.behaviour(o); err != nil {
			return err
		}
	}
	return nil
}

func (p *graphPlan) unresolvedReferences() error {
	for pair, reason := range p.edges {
		if _, ok := p.tasks[pair[0]]; !ok {
			if _, created := p.nodes[pair[0]]; !created {
				return fmt.Errorf("missing consumer %s", pair[0])
			}
		}
		if _, ok := p.tasks[pair[1]]; ok {
			continue
		}
		if _, created := p.nodes[pair[1]]; created {
			continue
		}
		delete(p.edges, pair)
		parent := pair[0]
		owner := p.tasks[parent].WorkItem
		if n, created := p.nodes[parent]; created {
			owner = n.Owner
			parent = n.Parent
		}
		if owner == "" {
			return fmt.Errorf("no allocation for %s", pair[0])
		}
		id := p.resolve(parent, "missing "+pair[1], "Identify and verify the missing supplier "+pair[1]+" for "+pair[0]+" ("+reason+").")
		if pair[0] != parent {
			p.depend(pair[0], id, "missing supplier")
		}
	}
	return nil
}

func (p *graphPlan) contextualize(o discovery.Obligation) error {
	// The original use-case Green already owns aggregate acceptance.
	if strings.HasPrefix(o.ID, "Behavior.Aggregate.") {
		return nil
	}
	parent, ok := p.tasks[o.Parent]
	if !ok {
		return fmt.Errorf("unknown parent %s", o.Parent)
	}
	if parent.State == "completed" {
		// Existing accepted work needs a verification obligation only when a
		// required observation cannot be established from its recorded evidence.
		if o.Unresolved != "" {
			check := parent.WorkItem + ".check"
			if v, ok := p.tasks[check]; ok && v.State != "completed" {
				p.resolve(check, o.ID, o.Unresolved)
			}
		}
		return nil
	}
	if o.Parent == "DesignControl.UC01" && len(o.Cases) == 1 {
		switch o.Cases[0] {
		case "VC-UC01-05", "VC-UC01-06", "VC-UC01-09":
			return nil
		}
	}
	if o.ID == o.Parent {
		return fmt.Errorf("behaviour shadows parent %s", o.ID)
	}
	return p.behaviour(o)
}
