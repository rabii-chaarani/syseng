package artifactgeneration

import (
	"go/ast"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceGoParameterReference(evidence brokercontracts.SourceExpression, unit *sourceGoUnit, declaration *sourceGoDeclaration) (ast.Expr, string, error) {
	if len(evidence.Operands) == 0 {
		if parameter, found := sourceGoLocal(*evidence.Value, unit, declaration); found {
			if parameter.typeIdentity != evidence.TypeIdentity {
				return nil, "", sourceGoExpressionError{message: "Go parameter reference has the wrong type"}
			}
			return ast.NewIdent(parameter.name), parameter.typeIdentity, nil
		}
	}
	return nil, "", sourceGoExpressionError{message: "unresolved qualified Go definition " + *evidence.Value}
}

func sourceGoLocal(value string, unit *sourceGoUnit, declaration *sourceGoDeclaration) (sourceGoParameter, bool) {
	for _, input := range declaration.inputs {
		if value == input.name || value == unit.evidence.QualifiedName+"::"+input.name || value == declaration.evidence.QualifiedName+"::"+input.name {
			return input, true
		}
	}
	return sourceGoParameter{}, false
}
