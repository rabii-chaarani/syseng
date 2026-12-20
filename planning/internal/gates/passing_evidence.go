package gates

import "fmt"

type check struct {
	Name     string   `json:"name"`
	Result   string   `json:"result"`
	Evidence artifact `json:"evidence"`
}

type review struct {
	Reviewer    string   `json:"reviewer"`
	Independent bool     `json:"independent"`
	Result      string   `json:"result"`
	Evidence    artifact `json:"evidence"`
}

func validateCheck(label string, value check) error {
	if value.Name == "" || value.Result != "pass" {
		return fmt.Errorf("%s evidence must be named and pass", label)
	}
	return verifyArtifact(label, value.Evidence)
}

func validateReview(label string, value review) error {
	if value.Reviewer == "" || !value.Independent || value.Result != "pass" {
		return fmt.Errorf("%s requires a passing independent review with reviewer identity", label)
	}
	return verifyArtifact(label+" review", value.Evidence)
}
