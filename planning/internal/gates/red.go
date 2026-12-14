package gates

import "fmt"

type redProof struct {
	AcceptanceID  string   `json:"acceptance_id"`
	Acceptance    artifact `json:"acceptance"`
	TestID        string   `json:"test_id"`
	TestCommand   string   `json:"test_command"`
	TestSource    artifact `json:"test_source"`
	Result        string   `json:"result"`
	FailureClass  string   `json:"failure_class"`
	FailureReason string   `json:"failure_reason"`
	Run           artifact `json:"run"`
}

func validateRed(value *redProof) error {
	if value.AcceptanceID == "" || value.TestID == "" || value.TestCommand == "" || value.FailureReason == "" {
		return fmt.Errorf("Red evidence requires acceptance id, test id, command, and expected failure reason")
	}
	if value.Result != "fail" || value.FailureClass != "expected" {
		return fmt.Errorf("Red evidence must record the expected test failure")
	}
	return verifyTestArtifacts("Red", value.Acceptance, value.TestSource, value.Run)
}

func verifyTestArtifacts(phase string, acceptance, source, run artifact) error {
	if err := verifyArtifact(phase+" acceptance", acceptance); err != nil {
		return err
	}
	if err := verifyArtifact(phase+" test source", source); err != nil {
		return err
	}
	return verifyArtifact(phase+" test run", run)
}
