package artifactgeneration

import (
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceScriptExpression(expression *sourcePortableExpression, unit *sourcePortableUnit, caller *sourcePortableDeclaration, importedNames map[string]string) (string, error) {
	if expression == nil {
		return "", fmt.Errorf("missing script expression")
	}
	if _, ok := sourceScriptType(expression.typeIdentity); !ok {
		return "", fmt.Errorf("unsupported script expression type %q", expression.typeIdentity)
	}
	switch expression.form {
	case brokercontracts.SourceExpressionFormLiteral:
		return sourceScriptLiteral(expression.typeIdentity, expression.value)
	case brokercontracts.SourceExpressionFormQualifiedReference:
		return sourceScriptReferenceExpression(expression, unit, caller, importedNames)
	case brokercontracts.SourceExpressionFormModelOperator:
		return sourceScriptOperatorExpression(expression, unit, caller, importedNames)
	default:
		return "", fmt.Errorf("unsupported script expression form %q", expression.form)
	}
}

func sourceScriptReferenceExpression(expression *sourcePortableExpression, unit *sourcePortableUnit, caller *sourcePortableDeclaration, importedNames map[string]string) (string, error) {
	if expression.local != nil {
		if len(expression.operands) != 0 || expression.local.typeIdentity != expression.typeIdentity {
			return "", fmt.Errorf("invalid script local reference")
		}
		return expression.local.name, nil
	}
	return sourceScriptCallExpression(expression, unit, caller, importedNames)
}
