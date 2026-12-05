package modeladapter

import (
	"errors"
	"fmt"
)

type scenarioInputSpec struct {
	name       string
	typeName   string
	minimum    int
	maximum    int
	unique     bool
	hasDefault bool
}

func (m *scenarioAPIModel) inputSpecs(scenario apiElement) ([]scenarioInputSpec, error) {
	specs := make([]scenarioInputSpec, 0, len(scenario.Input))
	seen := make(map[string]bool, len(scenario.Input))
	projected := make(map[string]struct{}, len(scenario.Input))
	for _, reference := range scenario.Input {
		input, ok := m.byID[reference.ID]
		if !ok {
			return nil, errors.New("OpenSysML scenario input projection is incomplete")
		}
		spec, err := m.inputSpec(input)
		if err != nil {
			return nil, err
		}
		if seen[spec.name] {
			return nil, fmt.Errorf("OpenSysML scenario input name is ambiguous: %s", spec.name)
		}
		seen[spec.name] = true
		projected[input.ID] = struct{}{}
		specs = append(specs, spec)
	}
	for _, element := range m.elements {
		if element.Owner.ID == scenario.ID && (element.Direction == "in" || element.Direction == "inout") {
			if _, ok := projected[element.ID]; !ok {
				return nil, errors.New("OpenSysML scenario input projection is incomplete")
			}
		}
	}
	return specs, nil
}
