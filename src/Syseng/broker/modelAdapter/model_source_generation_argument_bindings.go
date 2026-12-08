package modeladapter

import (
	"errors"
	"fmt"
)

func (p *sourceGenerationProjector) namedInvocationPins(call apiElement, facts *sourceGenerationFacts) (map[string]apiReference, error) {
	if len(call.Argument) != len(call.Input) {
		return nil, errors.New("invocation arguments do not match the input pins")
	}
	named := make(map[string]apiReference)
	for index, pin := range call.Input {
		argument, err := p.invocationPinArgument(pin, call.Argument[index], facts)
		if err != nil {
			return nil, fmt.Errorf("resolve invocation input %d: %w", index, err)
		}
		if argument.ArgumentName == "" {
			continue
		}
		if _, exists := named[argument.ArgumentName]; exists {
			return nil, fmt.Errorf("invocation binds input %q more than once", argument.ArgumentName)
		}
		named[argument.ArgumentName] = pin
	}
	return named, nil
}
