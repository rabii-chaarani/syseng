package main

import (
	"database/sql"
	"encoding/json"

	"github.com/rabii-chaarani/syseng/planning/internal/acceptance"
)

func resolveTask(tx *sql.Tx, s snapshot, t taskView) acceptance.Brief {
	scope := t.ID
	if t.ImplementationTask != nil {
		scope = *t.ImplementationTask
	}
	if t.State == "completed" {
		return historicalBrief(tx, scope, t)
	}
	pin := s.Approved["revision"]
	if n, ok := acceptance.Native(scope); ok {
		if (t.ID != scope && t.ID != scope+".red") || !nativeApproved(tx, scope) || !nativePair(tx, n) {
			return acceptance.Brief{Scope: scope, Gap: "native R2 approvals, Mac disposition or pair definition missing or changed"}
		}
		pin = n.Model
	}
	if !acceptsModel(tx, t.ID, pin, s) {
		return acceptance.Brief{Scope: scope, Gap: "no matching approved model for this task"}
	}
	return acceptance.Resolve(pin, scope, t.ModelElements, t.VerificationCases)
}

// A reconstruction from today's model cannot attest to a historical receipt.
func historicalBrief(tx *sql.Tx, scope string, t taskView) acceptance.Brief {
	var prior proofHeader
	if t.Evidence == nil || json.Unmarshal([]byte(*t.Evidence), &prior) != nil || prior.Model.SHA256 == "" {
		return acceptance.Brief{Scope: scope, Gap: "historical model and acceptance binding unavailable"}
	}
	b := acceptance.Resolve(prior.Model.SHA256, scope, t.ModelElements, t.VerificationCases)
	r := request{task: t.ID, command: "complete", evidence: *t.Evidence}
	if b.Gap == "" && checkAcceptance(&b, r) != nil && !equivalentCoverage(tx, &b, r) {
		b.Gap = "historical evidence lacks a matching acceptance binding"
	}
	return b
}
