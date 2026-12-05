package modeladapter

import (
	"fmt"
	"strings"
)

func parseSuppliedScenarioInput(raw string, specs map[string]scenarioInputSpec) (preparedScenarioInput, error) {
	name, value, ok := strings.Cut(raw, "=")
	if !ok || name == "" {
		return preparedScenarioInput{}, fmt.Errorf("scenario input must use name=value syntax: %q", raw)
	}
	spec, ok := specs[name]
	if !ok {
		return preparedScenarioInput{}, fmt.Errorf("scenario input %s is not declared", name)
	}
	typed, err := parseScenarioInputValue(spec.typeName, value)
	if err != nil {
		return preparedScenarioInput{}, fmt.Errorf("scenario input %s: %w", name, err)
	}
	return preparedScenarioInput{name: name, typeName: spec.typeName, raw: raw, value: typed}, nil
}
