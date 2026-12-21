package artifactgeneration

import (
	"os"
	"slices"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// Project matching aliases onto a private copy. The modeled workflow decides
// whether zero, one, or multiple candidates match the original request.
func structureCandidates(key string, model bc.SubmittedModel) bc.SubmittedModel {
	if os.Getenv("SYSENG_ENABLE_ARTIFACT_SETUP") != "1" || key == "" || strings.Contains(key, "::") {
		return model
	}
	// A top-level canonical key takes precedence over all suffix aliases.
	for _, c := range model.Components {
		if c.SelectionKey == key {
			return model
		}
	}
	model.Components = slices.Clone(model.Components)
	for i, c := range model.Components {
		if strings.HasSuffix(c.SelectionKey, "::"+key) {
			model.Components[i].SelectionKey = key
		}
	}
	return model
}
