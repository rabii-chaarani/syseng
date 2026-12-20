package gates

import "fmt"

type greenProof struct {
	AcceptanceID   string   `json:"acceptance_id"`
	Acceptance     artifact `json:"acceptance"`
	TestID         string   `json:"test_id"`
	TestCommand    string   `json:"test_command"`
	TestSource     artifact `json:"test_source"`
	Result         string   `json:"result"`
	Run            artifact `json:"run"`
	RequiredChecks []check  `json:"required_checks"`
	Review         review   `json:"review"`
}

func validateGreen(value *greenProof) error {
	if value.AcceptanceID == "" || value.TestID == "" || value.TestCommand == "" {
		return fmt.Errorf("Green evidence requires acceptance id, test id, and command")
	}
	if value.Result != "pass" {
		return fmt.Errorf("Green evidence must record a passing paired test")
	}
	if err := verifyTestArtifacts("Green", value.Acceptance, value.TestSource, value.Run); err != nil {
		return err
	}
	if err := validateGreenChecks(value.RequiredChecks); err != nil {
		return err
	}
	return validateReview("Green", value.Review)
}
