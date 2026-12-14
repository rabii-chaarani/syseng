package modeladapter

import (
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (p *sourceGenerationProjector) expression(id, expectedType string, visiting map[string]struct{}, facts *sourceGenerationFacts) (contracts.SourceExpression, error) {
	if _, seen := visiting[id]; seen {
		return contracts.SourceExpression{}, errors.New("expression graph contains a cycle")
	}
	element, err := p.factElement(id, facts)
	if err != nil {
		return contracts.SourceExpression{}, err
	}
	visiting[id] = struct{}{}
	defer delete(visiting, id)
	switch element.Type {
	case "FeatureReferenceExpression":
		return p.projectFeatureReference(element, expectedType, facts)
	case "OperatorExpression":
		return p.projectOperatorExpression(element, expectedType, visiting, facts)
	case "InvocationExpression":
		return p.projectInvocationExpression(element, expectedType, visiting, facts)
	default:
		return p.projectLiteralExpression(element, expectedType)
	}
}
