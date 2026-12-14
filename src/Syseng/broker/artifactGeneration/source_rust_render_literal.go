package artifactgeneration

import "strings"

func sourceRustLiteralExpression(expression *sourcePortableExpression) (string, error) {
	switch expression.typeIdentity {
	case "ScalarValues::String":
		return "String::from(" + sourceRustStringLiteral(expression.value) + ")", nil
	case "ScalarValues::Integer":
		if expression.value == "-9223372036854775808" {
			return "i64::MIN", nil
		}
		return expression.value, nil
	case "ScalarValues::Real":
		if strings.ContainsAny(expression.value, ".eE") {
			return expression.value, nil
		}
		return expression.value + ".0", nil
	default:
		return expression.value, nil
	}
}
