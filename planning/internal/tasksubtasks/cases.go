// A Green may cite cases for adjacent behavior. The Red's owned cases
// determine which observations it can replay as scoped implementation work.
// Keep first-occurrence case order so evidence follows the parent's plan.
package tasksubtasks

import "slices"

func (s Source) caseCriteria(red Source) []criterion {
	paths := fixturePaths(s.VerificationTests)
	criteria := make([]criterion, 0, len(s.VerificationCases))
	seen := make(map[string]bool, len(s.VerificationCases))
	for _, id := range s.VerificationCases {
		if id == "" || seen[id] || (s.Phase == "green" && !slices.Contains(red.VerificationCases, id)) {
			continue
		}
		seen[id] = true
		criteria = append(criteria, criterion{key: "case." + id, label: id, caseID: id, fixture: paths[id],
			acceptance: "Use only the observation of " + id + " owned by this task. " + s.behavior()})
	}
	return criteria
}
