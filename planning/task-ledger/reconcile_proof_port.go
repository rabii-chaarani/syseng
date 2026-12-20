package main

import (
	"fmt"
	"strings"
)

func (observation targetedObservation) verifyPort(t taskView) error {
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
