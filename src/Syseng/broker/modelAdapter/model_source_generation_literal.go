package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func (p *sourceGenerationProjector) projectLiteralExpression(element apiElement, expectedType string) (contracts.SourceExpression, error) {
	scalar, err := p.literalScalar(element)
	if err != nil {
		return contracts.SourceExpression{}, err
	}
	typeName := "ScalarValues::" + scalar
	if err := requireSourceType(typeName, expectedType); err != nil {
		return contracts.SourceExpression{}, err
	}
	value, err := literalText(element.Value, scalar)
	if err != nil {
		return contracts.SourceExpression{}, err
	}
	return contracts.SourceExpression{
		Form: contracts.SourceExpressionFormLiteral, Value: stringPointer(value), TypeIdentity: typeName,
		Operands: []contracts.SourceExpression{},
	}, nil
}
