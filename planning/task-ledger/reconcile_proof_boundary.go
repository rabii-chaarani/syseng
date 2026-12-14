package main

import (
	"fmt"
	"strings"
)

func (observation targetedObservation) verifyBoundary(t taskView) error {
	if strings.HasPrefix(t.Outcome, "Prove authenticated positive draft admission") {
		for _, condition := range []*bool{observation.Admitted, observation.WriterReady, observation.ScenarioAbsent} {
			if condition == nil || !*condition {
				return fmt.Errorf("positive admission requires admission, writer readiness and authoritative scenario absence")
			}
		}
	}
	return observation.verifyPort(t)
}
