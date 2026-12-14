package modeladapter

import (
	"fmt"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (p *sourceGenerationProjector) outputExpression(ref apiReference, declaredResult string, facts *sourceGenerationFacts) (*contracts.SourceExpression, error) {
	feature, err := p.factElement(ref.ID, facts)
	if err != nil {
		return nil, fmt.Errorf("output feature: %w", err)
	}
	expressionID, err := p.featureValue(feature)
	if err != nil {
		return nil, fmt.Errorf("output %s value: %w", feature.QualifiedName, err)
	}
	expressionID, err = outputValueID(expressionID, declaredResult)
	if err != nil {
		return nil, fmt.Errorf("output %s result: %w", feature.QualifiedName, err)
	}
	if expressionID == "" {
		return nil, nil
	}
	expectedType, err := p.model.typeName(feature.TypedBy)
	if err != nil {
		return nil, fmt.Errorf("output %s type: %w", feature.QualifiedName, err)
	}
	expression, err := p.expression(expressionID, expectedType, make(map[string]struct{}), facts)
	if err != nil {
		return nil, fmt.Errorf("output %s expression: %w", feature.QualifiedName, err)
	}
	return &expression, nil
}
