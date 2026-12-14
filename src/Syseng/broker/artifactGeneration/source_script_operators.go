package artifactgeneration

import "fmt"

func sourceScriptOperatorExpression(expression *sourcePortableExpression, unit *sourcePortableUnit, caller *sourcePortableDeclaration, importedNames map[string]string) (string, error) {
	if expression.typeIdentity != "ScalarValues::Boolean" || expression.value == "" {
		return "", fmt.Errorf("malformed script Boolean operator")
	}
	switch expression.value {
	case "not":
		return sourceScriptUnaryOperator(expression, unit, caller, importedNames)
	case "and", "or":
		return sourceScriptBinaryOperator(expression, unit, caller, importedNames)
	default:
		return "", fmt.Errorf("unsupported script model operator %q", expression.value)
	}
}

func sourceScriptUnaryOperator(expression *sourcePortableExpression, unit *sourcePortableUnit, caller *sourcePortableDeclaration, importedNames map[string]string) (string, error) {
	if len(expression.operands) != 1 {
		return "", fmt.Errorf("script not operator has the wrong operand count")
	}
	operand, err := sourceScriptExpression(expression.operands[0], unit, caller, importedNames)
	if err != nil {
		return "", err
	}
	return "!(" + operand + ")", nil
}
