package main

import "github.com/rabii-chaarani/syseng/planning/internal/nativequalification"

// verificationFixtures keeps approved IDs on their original UC02 owner while
// allowing the rejection scenario to omit one case deliberately.
func verificationFixtures(missingCase string) ([]map[string]any, []string) {
	cases := make([]map[string]any, 0, len(nativequalification.CaseIDs))
	ownedCases := make([]string, 0, len(nativequalification.CaseIDs))
	for _, id := range nativequalification.CaseIDs {
		if id == missingCase {
			continue
		}
		ownedCases = append(ownedCases, id)
		cases = append(cases, verificationCaseFixture(id))
	}
	return cases, ownedCases
}
