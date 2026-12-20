package artifactgeneration

import (
	"go/ast"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceGoOperands(evidence []brokercontracts.SourceExpression, unit *sourceGoUnit, declaration *sourceGoDeclaration, symbols, refs map[string]*sourceGoDeclaration, expectedType func(int) string) ([]ast.Expr, error) {
	operands := make([]ast.Expr, 0, len(evidence))
	for index, operand := range evidence {
		compiled, typeIdentity, err := sourceGoExpression(operand, unit, declaration, symbols, refs)
		if err != nil {
			return nil, err
		}
		if typeIdentity != expectedType(index) {
			return nil, sourceGoExpressionError{message: "Go expression operand type does not match the expected type"}
		}
		operands = append(operands, compiled)
	}
	return operands, nil
}
