package gates

import "fmt"

type resolution struct {
	Target   string   `json:"target"`
	Method   string   `json:"method"`
	Result   string   `json:"result"`
	Claim    string   `json:"claim"`
	Evidence artifact `json:"evidence"`
}

func validateResolution(value *resolution) error {
	if value.Target == "" || value.Method == "" || value.Claim == "" {
		return fmt.Errorf("resolution evidence requires a specific target, method, and claim")
	}
	if value.Result != "pass" {
		return fmt.Errorf("resolution evidence must record a pass")
	}
	return verifyArtifact("resolution", value.Evidence)
}
