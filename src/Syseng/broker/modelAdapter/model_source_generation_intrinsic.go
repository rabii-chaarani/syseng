package modeladapter

import (
	"errors"
	"fmt"
)

func (p *sourceGenerationProjector) intrinsicOperator(expression apiElement, facts *sourceGenerationFacts) (string, int, error) {
	isFunction := func(element apiElement) bool { return element.Type == "Function" }
	id, err := p.callableID(expression, isFunction)
	if err != nil {
		return "", 0, err
	}
	function, err := p.factElement(id, facts)
	if err != nil {
		return "", 0, err
	}
	if !isFunction(function) || apiReferenceID(expression.TypedBy) != id {
		return "", 0, errors.New("operator type and intrinsic function identity disagree")
	}
	intrinsic := booleanSourceIntrinsics[expression.Operator]
	if !function.IsLibraryElement || function.QualifiedName != intrinsic.name {
		return "", 0, fmt.Errorf("unsupported or inconsistent intrinsic operator %q (%s)", expression.Operator, function.QualifiedName)
	}
	return intrinsic.name, intrinsic.arity, nil
}

var booleanSourceIntrinsics = map[string]struct {
	name  string
	arity int
}{
	"and": {"ControlFunctions::and", 2},
	"or":  {"ControlFunctions::or", 2},
	"not": {"DataFunctions::not", 1},
}
