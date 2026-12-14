package modeladapter

import (
	"errors"
	"fmt"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (p *sourceGenerationProjector) expressionOperands(expression apiElement, expectedTypes []string, visiting map[string]struct{}, facts *sourceGenerationFacts) ([]contracts.SourceExpression, error) {
	if len(expression.Input) != len(expectedTypes) {
		return nil, fmt.Errorf("expression has %d ordered inputs, want %d", len(expression.Input), len(expectedTypes))
	}
	if len(expression.Input) == 0 && len(expression.Argument) > 0 {
		return nil, errors.New("expression arguments have no ordered input pins")
	}
	operands := make([]contracts.SourceExpression, 0, len(expression.Input))
	for index, pin := range expression.Input {
		id, err := p.inputPinValue(pin.ID, facts)
		if err != nil {
			return nil, fmt.Errorf("expression input pin %d: %w", index, err)
		}
		operand, err := p.expression(id, expectedTypes[index], visiting, facts)
		if err != nil {
			return nil, fmt.Errorf("expression input pin %d: %w", index, err)
		}
		operands = append(operands, operand)
	}
	return operands, nil
}
