// Package gates validates immutable, structured evidence before a task or stage
// can cross its delivery gate.
package gates

import (
	"fmt"
	"strings"
)

// Validate validates one phase receipt. evidence and redEvidence are JSON
// receipt contents, not filenames. Green requires the original Red receipt in
// redEvidence; every other phase requires redEvidence to be empty.
func Validate(phase, evidence, redEvidence string) error {
	gate, ok := deliveryPhases[phase]
	if !ok {
		return fmt.Errorf("unsupported delivery phase %q", phase)
	}
	if err := validatePairInput(phase, redEvidence); err != nil {
		return err
	}
	current, err := loadReceipt(phase, evidence, gate)
	if err != nil {
		return err
	}
	return gate.validate(current, redEvidence)
}

func validatePairInput(phase, redEvidence string) error {
	supplied := strings.TrimSpace(redEvidence) != ""
	if phase == "green" && !supplied {
		return fmt.Errorf("green evidence requires its paired Red receipt")
	}
	if phase != "green" && supplied {
		return fmt.Errorf("Red evidence is only valid for the Green phase")
	}
	return nil
}
