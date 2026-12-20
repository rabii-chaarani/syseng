package main

import "testing"

// caseIDs preserves the pinned sequence of reviewed cases in generated output.
func caseIDs(t *testing.T, cases []decodedVerificationTest) []string {
	t.Helper()
	ids := make([]string, len(cases))
	for index, test := range cases {
		ids[index] = test.ID
	}
	return ids
}

// equalStrings enforces exact sequence rather than set membership.
func equalStrings(first, second []string) bool {
	if len(first) != len(second) {
		return false
	}
	// Element-wise comparison rejects output that reorders approved cases.
	for index := range first {
		if first[index] != second[index] {
			return false
		}
	}
	return true
}
