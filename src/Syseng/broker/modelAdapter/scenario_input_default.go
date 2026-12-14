package modeladapter

import "errors"

// Preflight validates the pinned model before projection. Let the runner evaluate
// its owned default instead of materializing a substitute input in the adapter.
func (m *scenarioAPIModel) hasValidatedDefault(input apiElement) (bool, error) {
	if !input.IsDefault {
		return false, nil
	}
	valueRefs, err := apiReferences(input.Value)
	if err != nil || len(valueRefs) != 1 {
		return false, errors.New("OpenSysML scenario input default projection is incomplete")
	}
	value, exists := m.byID[valueRefs[0].ID]
	if !exists || value.Owner.ID != input.ID {
		return false, errors.New("OpenSysML scenario input default projection is incomplete")
	}
	return true, nil
}
