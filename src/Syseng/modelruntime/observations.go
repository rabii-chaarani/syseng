package modelruntime

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// ObservationSites names the modeled output slots an assembly must obtain from
// an authorized provider at each resolved call site.
type ObservationSites map[string][]string

// LoadWithObservations links explicit provider obligations into a component's
// compiled tables before a workflow can receive any caller data.
func LoadWithObservations(encoded string, expressions map[string]modelvalue.Expr, sites ...ObservationSites) (*Program, error) {
	if len(sites) == 0 {
		return Load(encoded, expressions)
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal([]byte(encoded), &document); err != nil {
		return nil, err
	}
	if document == nil {
		return nil, fmt.Errorf("expected compiled behavior tables")
	}
	bindings := make(ObservationSites)
	if original := document["siteProviders"]; original != nil {
		if err := json.Unmarshal(original, &bindings); err != nil {
			return nil, err
		}
		if bindings == nil {
			bindings = make(ObservationSites)
		}
	}
	for _, registration := range sites {
		for site, outputs := range registration {
			if current, exists := bindings[site]; exists {
				if !slices.Equal(current, outputs) {
					return nil, fmt.Errorf("conflicting provider binding for %s", site)
				}
				continue
			}
			if len(outputs) == 0 {
				return nil, fmt.Errorf("provider binding for %s needs declared output slots", site)
			}
			bindings[site] = outputs
		}
	}
	bound, err := json.Marshal(bindings)
	if err != nil {
		return nil, err
	}
	document["siteProviders"] = bound
	content, err := json.Marshal(document)
	if err != nil {
		return nil, err
	}
	return Load(string(content), expressions)
}
