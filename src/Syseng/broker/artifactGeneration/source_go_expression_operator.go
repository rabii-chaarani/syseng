package artifactgeneration

import (
	"go/ast"
	"go/token"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type sourceGoOperatorSpec struct {
	token token.Token
	arity int
}

var sourceGoOperators = map[string]sourceGoOperatorSpec{
	"and": {token: token.LAND, arity: 2},
	"or":  {token: token.LOR, arity: 2},
	"not": {token: token.NOT, arity: 1},
}

func sourceGoOperator(evidence brokercontracts.SourceExpression, unit *sourceGoUnit, declaration *sourceGoDeclaration, symbols, refs map[string]*sourceGoDeclaration) (ast.Expr, string, error) {
	if evidence.Value == nil || evidence.TypeIdentity != "ScalarValues::Boolean" {
		return nil, "", sourceGoExpressionError{message: "Go Boolean operator is malformed"}
	}
	operator, supported := sourceGoOperators[*evidence.Value]
	if !supported {
		return nil, "", sourceGoExpressionError{message: "unsupported Go model operator " + *evidence.Value}
	}
	if len(evidence.Operands) != operator.arity {
		return nil, "", sourceGoExpressionError{message: "Go model operator has the wrong operand count"}
	}
	operands, err := sourceGoOperands(evidence.Operands, unit, declaration, symbols, refs, func(int) string {
		return evidence.TypeIdentity
	})
	if err != nil {
		return nil, "", err
	}
	if operator.arity == 1 {
		return &ast.UnaryExpr{Op: operator.token, X: operands[0]}, evidence.TypeIdentity, nil
	}
	return &ast.BinaryExpr{X: operands[0], Op: operator.token, Y: operands[1]}, evidence.TypeIdentity, nil
}
