package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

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
	var observation struct {
		Target, Criterion, Model, Source, Boundary, Observed, Result string
		Cases                                                        map[string]string
		Correlated                                                   bool
		Admitted                                                     *bool
		WriterReady                                                  *bool `json:"writer_ready"`
		ScenarioAbsent                                               *bool `json:"scenario_absent"`
	}
	if err = json.Unmarshal(raw, &observation); err != nil {
		return fmt.Errorf("expected a targeted observation JSON: %w", err)
	}
	if observation.Target != t.ID || observation.Criterion != fingerprint([]byte(t.Outcome)) || observation.Model != proof.Model.SHA256 || observation.Source != proof.Source.Revision {
		return fmt.Errorf("targeted observation does not bind the resolution, criterion, model and source")
	}
	if strings.TrimSpace(observation.Observed) == "" || observation.Result != "pass" || observation.Boundary != proof.Resolution.Method {
		return fmt.Errorf("targeted observation is missing a passing result at the required boundary")
	}
	if strings.HasPrefix(t.Outcome, "Prove authenticated positive draft admission") {
		for _, condition := range []*bool{observation.Admitted, observation.WriterReady, observation.ScenarioAbsent} {
			if condition == nil || !*condition {
				return fmt.Errorf("positive admission requires admission, writer readiness and authoritative scenario absence")
			}
		}
	}
	if strings.HasPrefix(t.Outcome, "Verify VC-UC04-01") {
		if observation.Boundary != "component-port" || observation.Cases["VC-UC04-01"] != "pass" || observation.Cases["VC-UC04-02"] != "pass" {
			return fmt.Errorf("UC04 needs both component-port observations")
		}
	}
	if strings.Contains(t.Outcome, "correlated production provider evidence") && (!observation.Correlated || observation.Boundary != "production-provider") {
		return fmt.Errorf("require correlated production-provider evidence")
	}
	return nil
}
