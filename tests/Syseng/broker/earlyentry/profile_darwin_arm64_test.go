package main

import (
	"strings"

	"testing"
)

func TestEarlyProfileAttribution(t *testing.T) {
	t.Chdir("../../../..")
	const pin = "4d75c4f28d6e5de9edb06931743f88c7020a0ca72a3b09571a600cde362e0f2e"
	if got, err := fingerprint(fixtures); err != nil || got != pin {
		t.Fatalf("entry fingerprint %q, %v", got, err)
	}
	const row = "admitted operation=simulate-early AttemptId:ab Fingerprint:" + pin + "} ScenarioId:" + scenario + "}\n"
	if id, err := admission([]byte(row), pin); id != "ab" || err != nil {
		t.Fatalf("valid admission %s %v", id, err)
	}
	for _, text := range []string{"", row + row, row[:len(row)-2] + "Other}\n", row + "\xff", strings.Replace(row, " Fingerprint:", " \rFingerprint:", 1)} {
		if _, err := admission([]byte(text), pin); err == nil || err.Error() != "unmatched protected invocation" {
			t.Fatalf("invalid profile: %v", err)
		}
	}
}

func TestGraphFieldNames(t *testing.T) {
	for _, graph := range []string{
		`{"Subject":"S","actions":[{"scope":"S"}]}`,
		`{"subject":"S","Actions":[{"scope":"S"}]}`,
		`{"subject":"S","actions":[{"Scope":"S"}]}`,
	} {
		if matchesGraph([]byte(graph), "S") {
			t.Fatalf("accepted %s", graph)
		}
	}
}
