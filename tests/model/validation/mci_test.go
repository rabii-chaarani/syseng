//go:build syseng_mci

// The explicit validation suite requires the pinned JamieD extension and Node.
package main

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestMCI(t *testing.T) {
	out, diag := runCase(t, map[string]string{workflowPath: fixture(t, "workflow10.sysml.txt")}, 0)
	if !regexp.MustCompile("Model Complexity Index for model/"+regexp.QuoteMeta(workflowPath)+`: \d+/100`).MatchString(out) || strings.Contains(diag, "error[workflow-complexity]") {
		t.Fatal(out, diag)
	}
	path := "behaviour/state_machines/lifecycle.sysml"
	for _, args := range [][]string{nil, {"--complexity-only"}} {
		for _, score := range []int{49, 50} {
			out, diag := runCase(t, map[string]string{path: fixture(t, fmt.Sprintf("mci%d.sysml.txt", score))}, score-49, args...)
			if !strings.Contains(out, fmt.Sprintf("Model Complexity Index for model/%s: %d/100", path, score)) || strings.Count(diag, "error[model-complexity-index]") != score-49 {
				t.Fatal(out, diag)
			}
		}
	}
}
