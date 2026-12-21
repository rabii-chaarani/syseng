package artifactgeneration

import (
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"os"
	"strings"
)

// Resolve a short name only when one component owns it. Leave unmatched
// requests to the modeled workflow so its failure precedence is preserved.
func structureSelection(key string, model brokercontracts.SubmittedModel) string {
	if os.Getenv("SYSENG_ENABLE_ARTIFACT_SETUP") != "1" || key == "" || strings.Contains(key, "::") {
		return key
	}
	match := ""
	for _, c := range model.Components {
		if c.SelectionKey == key {
			return key
		}
		if strings.HasSuffix(c.SelectionKey, "::"+key) {
			if match != "" {
				return key
			}
			match = c.SelectionKey
		}
	}
	if match == "" {
		return key
	}
	return match
}
