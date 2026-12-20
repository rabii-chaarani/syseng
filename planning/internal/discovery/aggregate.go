package discovery

import (
	"slices"
	"strings"
)

func aggregateObligation(parent Task, cases []Obligation, tasks map[string]Task) Obligation {
	aggregate := Obligation{ID: aggregateID(parent.ID), Parent: parent.ID}
	issues := make(obligationIssues)
	aggregate.Cases, aggregate.Prerequisites = aggregateCases(parent, cases, issues)
	aggregate.Owner = aggregateOwner(cases)
	if aggregate.Owner == "" {
		issues["aggregate cases do not establish one common owner"] = true
	}
	aggregate.Outcome = "All model-backed verification cases for parent " + parent.ID + " pass together."
	if strings.TrimSpace(parent.Group) == "" {
		issues["parent task has no group for aggregate acceptance"] = true
	} else {
		aggregate.Outcome = "All model-backed verification cases in group " + parent.Group + " for parent " + parent.ID + " pass together."
	}
	issues.noteGeneratedIDCollisions(tasks, aggregate.ID, "generated aggregate")
	aggregate.Unresolved = issues.join()
	return aggregate
}

func aggregateCases(parent Task, cases []Obligation, issues obligationIssues) ([]string, []string) {
	caseIDs := make([]string, 0, len(cases))
	prerequisites := slices.Clone(parent.Prerequisites)
	for _, obligation := range cases {
		caseID := obligation.Cases[0]
		caseIDs = append(caseIDs, caseID)
		if obligation.Unresolved != "" {
			issues["aggregate contains unresolved case "+caseID] = true
		}
		prerequisites = append(prerequisites, obligation.ID+".green")
	}
	slices.Sort(caseIDs)
	slices.Sort(prerequisites[len(parent.Prerequisites):])
	return caseIDs, uniqueStrings(prerequisites)
}

func aggregateOwner(cases []Obligation) string {
	owner := cases[0].Owner
	for _, obligation := range cases[1:] {
		if obligation.Owner != owner {
			return ""
		}
	}
	return owner
}
