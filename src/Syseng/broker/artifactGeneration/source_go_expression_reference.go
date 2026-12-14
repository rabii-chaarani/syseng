package artifactgeneration

import (
	"go/ast"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceGoReference(evidence brokercontracts.SourceExpression, unit *sourceGoUnit, declaration *sourceGoDeclaration, symbols, refs map[string]*sourceGoDeclaration) (ast.Expr, string, error) {
	if evidence.Value == nil || *evidence.Value == "" {
		return nil, "", sourceGoExpressionError{message: "qualified Go reference is missing its identity"}
	}
	target, declared := symbols[*evidence.Value]
	if target != nil {
		return sourceGoInvoke(evidence, unit, declaration, symbols, refs, target)
	}
	if declared {
		return nil, "", sourceGoExpressionError{message: "unavailable qualified Go definition " + *evidence.Value}
	}
	return sourceGoParameterReference(evidence, unit, declaration)
}
