package modeladapter

import (
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (p *sourceGenerationProjector) projectInvocationExpression(element apiElement, expectedType string, visiting map[string]struct{}, facts *sourceGenerationFacts) (contracts.SourceExpression, error) {
	function, err := p.resolveInvocationFunction(element, facts)
	if err != nil {
		return contracts.SourceExpression{}, err
	}
	typeName, err := p.functionResultType(function, facts)
	if err != nil {
		return contracts.SourceExpression{}, err
	}
	if err := requireSourceType(typeName, expectedType); err != nil {
		return contracts.SourceExpression{}, err
	}
	operandTypes, err := p.functionInputTypes(function, facts)
	if err != nil {
		return contracts.SourceExpression{}, err
	}
	element.Input, err = p.invocationInputOrder(element, function.Input, facts)
	if err != nil {
		return contracts.SourceExpression{}, err
	}
	operands, err := p.expressionOperands(element, operandTypes, visiting, facts)
	if err != nil {
		return contracts.SourceExpression{}, err
	}
	return contracts.SourceExpression{
		Form: contracts.SourceExpressionFormModelOperator, Value: stringPointer(function.QualifiedName), TypeIdentity: typeName, Operands: operands,
	}, nil
}
