package artifactgeneration

import (
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceScriptOperatorPrecedence(operator string) int {
	if operator == "or" {
		return 1
	}
	return 2
}

func sourceScriptParenthesize(expression *sourcePortableExpression, value string, parentPrecedence int) string {
	if expression.form == brokercontracts.SourceExpressionFormModelOperator && sourceScriptOperatorPrecedence(expression.value) < parentPrecedence {
		return "(" + value + ")"
	}
	return value
}
