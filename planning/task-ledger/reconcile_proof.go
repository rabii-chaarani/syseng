package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type targetedObservation struct {
	Target, Criterion, Model, Source, Boundary, Observed, Result string
	Cases                                                        map[string]string
	Correlated                                                   bool
	Admitted                                                     *bool
	WriterReady                                                  *bool `json:"writer_ready"`
	ScenarioAbsent                                               *bool `json:"scenario_absent"`
}

// An observation is independently recorded by the targeted check. The outer
// receipt cannot turn an unrelated run or a denial into proof of admission.
func resolutionObservation(t taskView, proof proofHeader) error {
	if proof.Resolution.Target != t.ID {
		return fmt.Errorf("targeted evidence must name %s", t.ID)
	}
	raw, err := os.ReadFile(proof.Resolution.Evidence.Path)
	if err != nil {
		return err
	}
	if fingerprint(raw) != proof.Resolution.Evidence.SHA256 {
		return fmt.Errorf("observation changed during verification")
	}
	var observation targetedObservation
	if err = json.Unmarshal(raw, &observation); err != nil {
		return fmt.Errorf("expected a targeted observation JSON: %w", err)
	}
	return observation.check(t, proof)
}
