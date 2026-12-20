package modeladapter

import "fmt"

func (m *scenarioAPIModel) inputMultiplicity(input apiElement) (int, int, error) {
	minimum, err := m.bound(input.LowerBound, 1, false)
	if err != nil {
		return 0, 0, fmt.Errorf("scenario input %s lower multiplicity: %w", input.Name, err)
	}
	maximum, err := m.bound(input.UpperBound, 1, true)
	if err != nil {
		return 0, 0, fmt.Errorf("scenario input %s upper multiplicity: %w", input.Name, err)
	}
	if input.LowerBound.ID == "" && input.UpperBound.ID != "" {
		minimum = maximum
		if maximum < 0 {
			minimum = 0
		}
	}
	if maximum >= 0 && minimum > maximum {
		return 0, 0, fmt.Errorf("scenario input %s has invalid multiplicity", input.Name)
	}
	return minimum, maximum, nil
}
