package artifactgeneration

import (
	"fmt"
)

func sourceRustOperatorExpression(expression *sourcePortableExpression, grouped bool) (string, error) {
	switch expression.value {
	case "not":
		if len(expression.operands) != 1 {
			return "", fmt.Errorf("malformed Rust Boolean operator %s", expression.value)
		}
		return sourceRustUnaryOperator(expression, grouped)
	case "and", "or":
		if len(expression.operands) != 2 {
			return "", fmt.Errorf("malformed Rust Boolean operator %s", expression.value)
		}
		return sourceRustBooleanOperator(expression, grouped)
	default:
		return "", fmt.Errorf("malformed Rust Boolean operator %s", expression.value)
	}
}
