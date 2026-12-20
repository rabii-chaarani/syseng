package artifactgeneration

import (
	"fmt"
	"strings"
)

func sourceRustReferenceExpression(expression *sourcePortableExpression) (string, error) {
	if expression.local != nil {
		return expression.local.name, nil
	}
	if expression.reference == nil {
		return "", fmt.Errorf("unresolved Rust source reference")
	}
	arguments := make([]string, 0, len(expression.operands))
	for index, operand := range expression.operands {
		argument, err := sourceRustExpression(operand)
		if err != nil {
			return "", err
		}
		if expression.reference.inputs[index].typeIdentity == "ScalarValues::String" {
			argument = "(" + argument + ").clone()"
		}
		arguments = append(arguments, argument)
	}
	callee := "crate::" + strings.Join(expression.reference.unit.pathSegments, "::") + "::" + expression.reference.name
	return callee + "(" + strings.Join(arguments, ", ") + ")", nil
}
