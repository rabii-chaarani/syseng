package artifactgeneration

import (
	"go/ast"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceGoInvoke(evidence brokercontracts.SourceExpression, unit *sourceGoUnit, declaration *sourceGoDeclaration, symbols, refs map[string]*sourceGoDeclaration, target *sourceGoDeclaration) (ast.Expr, string, error) {
	if target.output == nil || target.output.typeIdentity != evidence.TypeIdentity || len(evidence.Operands) != len(target.inputs) {
		return nil, "", sourceGoExpressionError{message: "Go call signature does not match " + target.evidence.QualifiedName}
	}
	arguments, err := sourceGoOperands(evidence.Operands, unit, declaration, symbols, refs, func(index int) string {
		return target.inputs[index].typeIdentity
	})
	if err != nil {
		return nil, "", err
	}
	function, err := sourceGoCallee(target, unit, declaration)
	if err != nil {
		return nil, "", err
	}
	refs[target.evidence.QualifiedName] = target
	return &ast.CallExpr{Fun: function, Args: arguments}, target.output.typeIdentity, nil
}
