package gates

import "fmt"

type draft struct {
	ApprovedBase      string     `json:"approved_base"`
	ChangedPaths      []string   `json:"changed_paths"`
	Diff              artifact   `json:"diff"`
	Evidence          []artifact `json:"evidence"`
	FindingsDisclosed bool       `json:"findings_disclosed"`
	Findings          []string   `json:"findings"`
}

func validateDraft(value *draft) error {
	if !validRevision(value.ApprovedBase) {
		return fmt.Errorf("draft evidence requires an approved base revision")
	}
	if err := validateDraftPaths(value.ChangedPaths); err != nil {
		return err
	}
	if err := verifyArtifact("draft diff", value.Diff); err != nil {
		return err
	}
	if err := validateDraftEvidence(value.Evidence); err != nil {
		return err
	}
	return validateDraftFindings(value.FindingsDisclosed, value.Findings)
}

func validateDraftEvidence(evidence []artifact) error {
	if len(evidence) == 0 {
		return fmt.Errorf("draft evidence requires at least one linked verification artifact")
	}
	for i, item := range evidence {
		if err := verifyArtifact(fmt.Sprintf("draft evidence %d", i+1), item); err != nil {
			return err
		}
	}
	return nil
}
