package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

func checkBoundary(t taskView, phase, evidence string, proof proofHeader) error {
	if phase == "verification" {
		var v struct {
			Verification struct {
				Case     string `json:"case_id"`
				Boundary string
			}
		}
		if err := json.Unmarshal([]byte(evidence), &v); err != nil {
			return err
		}
		if len(t.VerificationCases) > 0 && !slices.Contains(t.VerificationCases, v.Verification.Case) && v.Verification.Case != t.ID {
			return fmt.Errorf("case outside scope of %s", t.ID)
		}
		if strings.HasSuffix(t.ID, ".check") && v.Verification.Boundary != "component-port" {
			return fmt.Errorf("component verification requires component-port evidence")
		}
	}
	if phase == "resolution" {
		return resolutionObservation(t, proof)
	}
	return nil
}
