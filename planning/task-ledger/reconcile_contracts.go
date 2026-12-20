package main

import (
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
