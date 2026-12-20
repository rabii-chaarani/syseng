package modeladapter

import (
	"errors"
	"fmt"
)

func (p *sourceGenerationProjector) invocationInputOrder(expression apiElement, declared []apiReference, facts *sourceGenerationFacts) ([]apiReference, error) {
	named, err := p.namedInvocationPins(expression, facts)
	if err != nil {
		return nil, err
	}
	if len(named) == 0 {
		return expression.Input, nil
	}
	if len(named) != len(expression.Input) || len(named) != len(declared) {
		return nil, errors.New("named invocation does not bind all declared inputs")
	}
	ordered := make([]apiReference, 0, len(declared))
	for _, input := range declared {
		name := p.model.byID[input.ID].Name
		pin, exists := named[name]
		if !exists {
			return nil, fmt.Errorf("named invocation does not bind input %q uniquely", name)
		}
		ordered = append(ordered, pin)
		delete(named, name)
	}
	return ordered, nil
}
