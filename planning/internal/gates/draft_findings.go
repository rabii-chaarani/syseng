package gates

import (
	"fmt"
	"strings"
)

func validateDraftFindings(disclosed bool, findings []string) error {
	if !disclosed || findings == nil {
		return fmt.Errorf("draft evidence must explicitly disclose findings, including an empty list")
	}
	for _, finding := range findings {
		if strings.TrimSpace(finding) == "" {
			return fmt.Errorf("draft disclosed findings must not contain empty entries")
		}
	}
	return nil
}
