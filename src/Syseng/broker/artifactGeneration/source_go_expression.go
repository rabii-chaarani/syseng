package artifactgeneration

import (
	"fmt"
	"go/ast"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceGoExpression(evidence brokercontracts.SourceExpression, unit *sourceGoUnit, declaration *sourceGoDeclaration, symbols map[string]*sourceGoDeclaration, refs map[string]*sourceGoDeclaration) (ast.Expr, string, error) {
	if _, supported := sourceGoType(evidence.TypeIdentity); !supported {
		return nil, "", sourceGoExpressionError{message: "unsupported Go expression type " + evidence.TypeIdentity}
	}
	switch evidence.Form {
	case brokercontracts.SourceExpressionFormLiteral:
		return sourceGoLiteral(evidence)
	case brokercontracts.SourceExpressionFormQualifiedReference:
		return sourceGoReference(evidence, unit, declaration, symbols, refs)
	case brokercontracts.SourceExpressionFormModelOperator:
		return sourceGoOperator(evidence, unit, declaration, symbols, refs)
	default:
		return nil, "", sourceGoExpressionError{message: fmt.Sprintf("unsupported Go expression form %q", evidence.Form)}
	}
}
