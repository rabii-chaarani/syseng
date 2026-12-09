package artifactgeneration

import (
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceRustExpression(expression *sourcePortableExpression) (string, error) {
	return sourceRustExpressionAt(expression, false)
}

func sourceRustExpressionAt(expression *sourcePortableExpression, grouped bool) (string, error) {
	switch expression.form {
	case brokercontracts.SourceExpressionFormLiteral:
		return sourceRustLiteralExpression(expression)
	case brokercontracts.SourceExpressionFormQualifiedReference:
		return sourceRustReferenceExpression(expression)
	case brokercontracts.SourceExpressionFormModelOperator:
		return sourceRustOperatorExpression(expression, grouped)
	default:
		return "", fmt.Errorf("unsupported Rust expression form %q", expression.form)
	}
}
