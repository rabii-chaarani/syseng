package modeladapter

import (
	"encoding/json"
	"fmt"
)

func requireSourceType(actual, expected string) error {
	if expected != "" && expected != actual {
		return fmt.Errorf("expression type %s does not match expected type %s", actual, expected)
	}
	return nil
}

func (p *sourceGenerationProjector) addTypeReferences(raw json.RawMessage, facts *sourceGenerationFacts) {
	references, err := apiReferences(raw)
	if err != nil {
		facts.gaps = appendUnique(facts.gaps, "resolved type references are malformed")
		return
	}
	for _, reference := range references {
		p.addResolvedReference(reference.ID, facts)
	}
}
