package main

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
)

// decodedTDDPlan keeps only the output fields exercised by the generator tests.
type decodedTDDPlan struct {
	Tasks               map[string]decodedTDDTask `json:"tasks"`
	BehaviorObligations []discovery.Obligation    `json:"behaviorObligations"`
}

// decodedTDDTask retains Model as raw JSON because its traced value is asserted separately.
type decodedTDDTask struct {
	Phase             string                    `json:"phase"`
	Outcome           string                    `json:"outcome"`
	Model             json.RawMessage           `json:"model"`
	Prerequisites     []string                  `json:"prerequisites"`
	VerificationTests []decodedVerificationTest `json:"verificationTests"`
}

// decodedVerificationTest avoids coupling these checks to unused output fields.
type decodedVerificationTest struct {
	ID string `json:"id"`
}

func readPlan(t *testing.T, path string) decodedTDDPlan {
	t.Helper()
	var plan decodedTDDPlan
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &plan); err != nil {
		t.Fatal(err)
	}
	return plan
}
