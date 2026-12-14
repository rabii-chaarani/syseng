// Keep model references in stable order so two exports of the same two
// scopes carry the same model trace and amendment identity.
package nativequalification

import (
	"encoding/json"
	"fmt"
)

// stringList decodes the model reference arrays without changing their order.
func stringList(raw, name string) ([]string, error) {
	var values []string
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return nil, fmt.Errorf("native qualification conflict: invalid %s: %w", name, err)
	}
	return values, nil
}

// unique retains first-seen model reference order while avoiding duplicate
// model references when the platform and UC02 task share an element.
func unique(values []string) []string {
	seen := make(map[string]bool, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}
