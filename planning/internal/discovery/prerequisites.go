package discovery

import (
	"slices"
)

func (inputs caseInputs) parentPrerequisites(parent Task, issues obligationIssues) []string {
	prerequisites := slices.Clone(parent.Prerequisites)
	for _, prerequisite := range parent.Prerequisites {
		if !canonicalID(prerequisite) {
			issues["parent task has a noncanonical prerequisite ID"] = true
		}
		dependency, exists := inputs.tasks[prerequisite]
		if !exists {
			issues["unresolved prerequisite "+prerequisite] = true
			continue
		}
		if inputs.cycleTasks[prerequisite] {
			issues["prerequisite "+prerequisite+" participates in a prerequisite cycle"] = true
		}
		if ownsBehavior(dependency) {
			prerequisites = inputs.appendBehaviorPrerequisites(prerequisites, dependency, issues)
		}
	}
	return uniqueStrings(prerequisites)
}

func (inputs caseInputs) appendBehaviorPrerequisites(prerequisites []string, dependency Task, issues obligationIssues) []string {
	caseIDs := slices.Clone(dependency.Cases)
	slices.Sort(caseIDs)
	for _, caseID := range caseIDs {
		if behaviorID, exists := inputs.behaviorIDs[caseID]; exists {
			prerequisites = append(prerequisites, behaviorID+".green")
		} else {
			issues["prerequisite "+dependency.ID+" has no discovered verification behavior"] = true
		}
	}
	return prerequisites
}

// An aggregate or downstream case keeps each prerequisite in its original
// position when multiple cases were consolidated into one procedure.
