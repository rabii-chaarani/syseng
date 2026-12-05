package modeladapter

import (
	"fmt"
	"slices"
)

type preparedScenarioInput struct {
	name     string
	typeName string
	raw      string
	value    any
}

func collectScenarioInputs(specs []scenarioInputSpec, supplied []string) ([]preparedScenarioInput, map[string][]any, error) {
	specsByName := make(map[string]scenarioInputSpec, len(specs))
	for _, spec := range specs {
		specsByName[spec.name] = spec
	}
	values := make(map[string][]any, len(specs))
	inputs := make([]preparedScenarioInput, 0, len(supplied))
	for _, raw := range supplied {
		input, err := parseSuppliedScenarioInput(raw, specsByName)
		if err != nil {
			return nil, nil, err
		}
		spec := specsByName[input.name]
		if spec.maximum >= 0 && len(values[input.name]) >= spec.maximum {
			return nil, nil, fmt.Errorf("scenario input %s exceeds its declared multiplicity", input.name)
		}
		if spec.unique && slices.Contains(values[input.name], input.value) {
			return nil, nil, fmt.Errorf("scenario input %s contains a repeated value", input.name)
		}
		values[input.name] = append(values[input.name], input.value)
		inputs = append(inputs, input)
	}
	return inputs, values, nil
}
