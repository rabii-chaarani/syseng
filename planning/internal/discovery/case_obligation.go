package discovery

// caseInputs holds the validated indexes shared by all obligations in a plan.
type caseInputs struct {
	verification verificationIndex
	tasks        map[string]Task
	behaviorIDs  map[string]string
	cycleTasks   map[string]bool
	manifest     generatedManifest
}

func (inputs caseInputs) caseObligation(parent Task, caseID string) Obligation {
	obligation := Obligation{ID: behaviorID(caseID), Parent: parent.ID, Cases: []string{caseID}}
	issues := make(obligationIssues)
	// Even a case with incomplete verification evidence must retain its
	// planned identity and prerequisite order for later reconciliation.
	issues.noteGeneratedIDCollisions(inputs.tasks, obligation.ID, "generated")
	obligation.Prerequisites = inputs.parentPrerequisites(parent, issues)
	issues.add(modelRevisionIssue(inputs.manifest.Model))
	if record, exists := inputs.verification.byCase[caseID]; exists {
		// Manifest metadata identifies the evidence to collect during Red.
		// A recorded Green pass is deliberately irrelevant at this stage.
		obligation.Owner = qualifiedOwner(record.Owner)
		obligation.Outcome = inputs.checkCaseEvidence(record, obligation.Owner, issues)
	} else {
		issues["generated Go manifest has no model-backed verification record for "+caseID] = true
	}
	if inputs.cycleTasks[parent.ID] {
		issues["parent task participates in a prerequisite cycle"] = true
	}
	// Diagnostic ordering is independent of the order in which checks run.
	obligation.Unresolved = issues.join()
	return obligation
}

func modelRevisionIssue(model string) string {
	// Discovery may run before generation, so an absent revision blocks only
	// the affected obligations instead of preventing a plan from being read.
	if model == "" {
		return "generated Go manifest has no model revision"
	}
	if !isSHA256(model) {
		return "generated Go manifest model revision is not a SHA-256 digest"
	}
	return ""
}
