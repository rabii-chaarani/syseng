package modeladapter

import (
	"fmt"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (p *sourceGenerationProjector) projectOperatorExpression(element apiElement, expectedType string, visiting map[string]struct{}, facts *sourceGenerationFacts) (contracts.SourceExpression, error) {
	const booleanType = "ScalarValues::Boolean"
	operatorName, arity, err := p.intrinsicOperator(element, facts)
	if err != nil {
		return contracts.SourceExpression{}, err
	}
	if expectedType != booleanType {
		return contracts.SourceExpression{}, fmt.Errorf("intrinsic %s is supported only for Boolean results", operatorName)
	}
	operandTypes := [2]string{booleanType, booleanType}
	operands, err := p.expressionOperands(element, operandTypes[:arity], visiting, facts)
	if err != nil {
		return contracts.SourceExpression{}, err
	}
	return contracts.SourceExpression{
		Form: contracts.SourceExpressionFormModelOperator, Value: stringPointer(element.Operator), TypeIdentity: expectedType, Operands: operands,
	}, nil
}
