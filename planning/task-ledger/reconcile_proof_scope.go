package main

import (
	"fmt"
	"strings"
)

func (observation targetedObservation) check(t taskView, proof proofHeader) error {
	if observation.Target != t.ID || observation.Criterion != fingerprint([]byte(t.Outcome)) || observation.Model != proof.Model.SHA256 || observation.Source != proof.Source.Revision {
		return fmt.Errorf("targeted observation does not bind the resolution, criterion, model and source")
	}
	if strings.TrimSpace(observation.Observed) == "" || observation.Result != "pass" || observation.Boundary != proof.Resolution.Method {
		return fmt.Errorf("targeted observation is missing a passing result at the required boundary")
	}
	return observation.verifyBoundary(t)
}
