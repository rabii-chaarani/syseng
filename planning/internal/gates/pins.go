package gates

import "fmt"

func validatePins(value *receipt, phase string) error {
	if !validRevision(value.Source.Revision) {
		return fmt.Errorf("%s evidence requires a 40- or 64-character source revision", phase)
	}
	if err := validSHA256("source tree", value.Source.TreeSHA256); err != nil {
		return fmt.Errorf("%s evidence: %w", phase, err)
	}
	if !validRevision(value.Model.Revision) {
		return fmt.Errorf("%s evidence requires a 40- or 64-character model revision", phase)
	}
	if err := validSHA256("model", value.Model.SHA256); err != nil {
		return fmt.Errorf("%s evidence: %w", phase, err)
	}
	if !value.Model.Approved {
		return fmt.Errorf("%s evidence requires an approved model pin", phase)
	}
	return nil
}
