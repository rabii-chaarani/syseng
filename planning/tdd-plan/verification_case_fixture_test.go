package main

import "strings"

func verificationCaseFixture(id string) map[string]any {
	return map[string]any{
		"id": id, "useCase": "UC02", "verificationCase": "SysengUC02Verification::" + id,
		"path":     "tests/native/UC02/" + strings.ToLower(id) + "_test.go",
		"verifies": []string{"R-UC02-01"}, "fixtureTag": "retained",
	}
}
