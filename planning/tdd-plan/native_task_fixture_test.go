package main

import (
	"strings"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

func nativeTaskFixture(target nativequalification.Target) map[string]any {
	platform := strings.TrimSuffix(target.Full, ".verify")
	return map[string]any{
		"group": platform, "label": target.Name,
		"outcome":       "Run the native platform acceptance checks.",
		"model":         []string{"Architecture::" + platform},
		"prerequisites": []string{"Planning.UC02"}, "verificationCases": []string{},
		// This field must survive the plan round trip even though this test decoder does not know it.
		"futureField": map[string]any{"preserved": true},
	}
}
