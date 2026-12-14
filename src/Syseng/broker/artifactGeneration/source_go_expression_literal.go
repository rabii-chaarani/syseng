package artifactgeneration

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

var sourceGoLiteralWriters = map[string]func(string) (ast.Expr, error){
	"ScalarValues::Boolean": sourceGoBooleanLiteral,
	"ScalarValues::Integer": sourceGoIntegerLiteral,
	"ScalarValues::Real":    sourceGoRealLiteral,
	"ScalarValues::String":  sourceGoStringLiteral,
}

func sourceGoLiteral(evidence brokercontracts.SourceExpression) (ast.Expr, string, error) {
	if evidence.Value == nil || len(evidence.Operands) != 0 {
		return nil, "", sourceGoExpressionError{message: "malformed Go literal"}
	}
	writer := sourceGoLiteralWriters[evidence.TypeIdentity]
	if writer == nil {
		return nil, "", sourceGoExpressionError{message: "unsupported Go literal type " + evidence.TypeIdentity}
	}
	literal, err := writer(*evidence.Value)
	if err != nil {
		return nil, "", sourceGoExpressionError{message: err.Error()}
	}
	return literal, evidence.TypeIdentity, nil
}

func sourceGoBooleanLiteral(value string) (ast.Expr, error) {
	if value != "true" && value != "false" {
		return nil, fmt.Errorf("invalid Boolean literal %q", value)
	}
	return ast.NewIdent(value), nil
}

func sourceGoStringLiteral(value string) (ast.Expr, error) {
	if unquoted, err := strconv.Unquote(value); err == nil {
		value = unquoted
	}
	return &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(value)}, nil
}
