package artifactgeneration

import (
	"fmt"
)

func sourceScriptBinaryOperator(expression *sourcePortableExpression, unit *sourcePortableUnit, caller *sourcePortableDeclaration, importedNames map[string]string) (string, error) {
	if len(expression.operands) != 2 {
		return "", fmt.Errorf("script %s operator has the wrong operand count", expression.value)
	}
	left, err := sourceScriptExpression(expression.operands[0], unit, caller, importedNames)
	if err != nil {
		return "", err
	}
	right, err := sourceScriptExpression(expression.operands[1], unit, caller, importedNames)
	if err != nil {
		return "", err
	}
	return sourceScriptOperatorToken(expression.value, expression.operands, left, right), nil
}

func sourceScriptOperatorToken(operator string, operands []*sourcePortableExpression, left, right string) string {
	precedence := sourceScriptOperatorPrecedence(operator)
	left = sourceScriptParenthesize(operands[0], left, precedence)
	right = sourceScriptParenthesize(operands[1], right, precedence)
	if operator == "and" {
		return left + " && " + right
	}
	return left + " || " + right
}
