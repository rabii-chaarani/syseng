package gates

import "fmt"

func validateGreenChecks(required []check) error {
	if len(required) == 0 {
		return fmt.Errorf("Green evidence requires at least one passing required check")
	}
	seen := make(map[string]bool, len(required))
	for _, check := range required {
		if check.Name == "" || check.Result != "pass" {
			return fmt.Errorf("Green required checks must be named and pass")
		}
		if seen[check.Name] {
			return fmt.Errorf("Green required check %q is duplicated", check.Name)
		}
		seen[check.Name] = true
		if err := verifyArtifact("Green check "+check.Name, check.Evidence); err != nil {
			return err
		}
	}
	return nil
}
