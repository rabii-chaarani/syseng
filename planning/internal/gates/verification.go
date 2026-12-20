package gates

import "fmt"

type verification struct {
	CaseID   string   `json:"case_id"`
	Boundary string   `json:"boundary"`
	Result   string   `json:"result"`
	Expected string   `json:"expected"`
	Observed string   `json:"observed"`
	Evidence artifact `json:"evidence"`
}

func validateVerification(value *verification) error {
	if value.CaseID == "" || value.Boundary == "" || value.Expected == "" || value.Observed == "" {
		return fmt.Errorf("verification evidence requires a case, required boundary, expected outcome, and observation")
	}
	if value.Result != "pass" {
		return fmt.Errorf("verification evidence must record a pass")
	}
	return verifyArtifact("verification", value.Evidence)
}
