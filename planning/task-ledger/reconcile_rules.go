package main

import (
	"database/sql"
	"strings"
)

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

func (p *graphPlan) classify() {
	// Tie unconsumed component changes to the first applicable verification.
	// Support tooling remains visible in the audit outside the delivery chain.
	consumed := map[string]bool{}
	for _, deps := range p.dependencies {
		for _, id := range deps {
			consumed[id] = true
		}
	}
	for _, id := range sortedIDs(p.tasks) {
		t := p.tasks[id]
		if !p.retained[id] && !consumed[id] && t.Phase != nil && *t.Phase == "verification" && id != "Syseng.integrated-evidence" && id != "WindowsX64.runner.readiness" && !supportGroup(t.WorkItem) {
			if _, ok := p.tasks["Syseng.integrated-evidence"]; ok {
				p.resolve("Syseng.integrated-evidence", "missing verification consumer "+id, "Establish the consumer or supporting scope for verification "+id+".")
			}
		}
		if t.Phase == nil || (*t.Phase != "green" && id != "WindowsX64.runner.readiness") || consumed[id] || p.retained[id] {
			continue
		}
		consumer := t.WorkItem + ".check"
		switch {
		case id == "WindowsX64.runner.readiness":
			consumer = "WindowsX64.verify"
		case id == "GoCompiler.uc02SaveReceiptProjection":
			consumer = "LocalBroker.correlatePlanningSaveReceipt"
		case id == "Syseng.UC05.nativeGo":
			consumer = "MacOSAppleSilicon.verify"
		case strings.HasPrefix(id, "LocalBroker."):
			consumer = "LocalBroker.verify-wiring"
		}
		if _, ok := p.tasks[consumer]; ok && consumer != id {
			p.depend(consumer, id, "component acceptance")
			continue
		}
		if _, ok := p.tasks["Syseng.integrated-evidence"]; ok && !supportGroup(t.WorkItem) && id != "Syseng.assemble" {
			p.resolve("Syseng.integrated-evidence", "unassigned "+id, "Identify the first verified consumer or supporting scope of "+id+" and preserve the evidence for that decision.")
		}
	}
}

func (p *graphPlan) blockers(tx *sql.Tx) error {
	// Retain unresolved work after a release clears the legacy detail field.
	rows, err := tx.Query("SELECT id,parent,identity FROM plan_nodes WHERE active=1 AND kind='blocker'")
	if err != nil {
		return err
	}
	for rows.Next() {
		var id, parent, identity string
		if err := rows.Scan(&id, &parent, &identity); err != nil {
			rows.Close()
			return err
		}
		t := p.tasks[id]
		var detail string
		if err := tx.QueryRow("SELECT outcome FROM tasks WHERE id=?", id).Scan(&detail); err != nil {
			rows.Close()
			return err
		}
		p.report.Reasons[id] = detail
		p.nodes[id] = node{ID: id, Parent: parent, Kind: "blocker", Owner: t.WorkItem, Identity: identity}
		p.depend(parent, id, "recorded blocker")
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range sortedIDs(p.tasks) {
		t := p.tasks[id]
		if t.State != "blocked" || t.Blocker == nil {
			continue
		}
		key := p.resolve(id, "recorded blocker", "Supply targeted evidence resolving: "+*t.Blocker)
		n := p.nodes[key]
		n.Kind = "blocker"
		p.nodes[key] = n
	}
	return nil
}
