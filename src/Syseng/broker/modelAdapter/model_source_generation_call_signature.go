package modeladapter

import (
	"errors"
	"fmt"
)

func (p *sourceGenerationProjector) functionInputTypes(function apiElement, facts *sourceGenerationFacts) ([]string, error) {
	types := make([]string, 0, len(function.Input))
	for _, ref := range function.Input {
		input, err := p.factElement(ref.ID, facts)
		if err != nil {
			return nil, fmt.Errorf("called definition input: %w", err)
		}
		typeName, err := p.model.typeName(input.TypedBy)
		if err != nil {
			return nil, fmt.Errorf("called definition input %s type: %w", input.Name, err)
		}
		types = append(types, typeName)
	}
	return types, nil
}

func (p *sourceGenerationProjector) functionResultType(function apiElement, facts *sourceGenerationFacts) (string, error) {
	if function.Type != "CalculationDefinition" && function.Type != "PartDefinition" {
		return "", errors.New("invoked definition has no supported result signature")
	}
	outputs := p.sourceOutputs(function)
	if len(outputs) != 1 {
		return "", errors.New("invoked definition must have one typed result")
	}
	result, err := p.factElement(outputs[0].ID, facts)
	if err != nil {
		return "", fmt.Errorf("called definition result: %w", err)
	}
	p.addTypeReferences(result.TypedBy, facts)
	return p.model.typeName(result.TypedBy)
}
