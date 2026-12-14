package main

// Conditions absent from historical plan exports. These rules use stable
// task identities, never serial numbers, prose matching or VC overlap.
func (p *graphPlan) contractRules() {
	const source = "DesignControl.UC01.workingDraftSource.red"
	const owner = "DesignControl.UC01.red"
	const denial = "LocalBroker.UC01.nativeDraftDenial"
	const interview = "LocalBroker.UC01.completeInterview"
	const artifact = "ArtifactGeneration.check"
	if _, ok := p.tasks[source]; ok {
		schedule := p.resolve(source, "current draft schedule", "Verify the owner-selected current stage order, pending head, immutable base and earlier approved inputs under one Design version.", interview)
		p.resolve(source, "positive draft admission", "Prove authenticated positive draft admission on the accepted baseline, writer readiness and atomic absence of conflicting scenario authority. Denial alone is insufficient.", schedule, "LocalBroker.UC01.nativeDesignRoute", "DesktopDeployment.UC01.draftRuleProvision")
		if _, ok := p.tasks[denial]; ok {
			p.depend(denial, schedule, "confirm actual schedule provenance")
			p.depend(source, denial, "verify the governed proposal route before the positive source test")
		}
	}
	if _, ok := p.tasks[owner]; ok {
		p.depend(owner, "Behaviour.DesignControl.UC01.readAgreement", "current retained agreement before simulation Red")
		p.depend(owner, "DesignControl.UC01.earlySimulationIngress", "authenticated ingress")
	}
	if _, ok := p.tasks[artifact]; ok {
		p.resolve(artifact, "UC04 owner port", "Verify VC-UC04-01 and VC-UC04-02 at the ArtifactGeneration workflow dispatch port, including exact scaffold, blockers, and retry state.", "ArtifactGeneration.UC04")
	}
	if _, ok := p.tasks["Syseng.wire.engineerWorkflow.red"]; ok {
		p.resolve("Syseng.wire.engineerWorkflow.red", "existing implementation", "Verify the existing engineer workflow wire and identify a genuine outstanding Red before dispatch.")
	}
}
