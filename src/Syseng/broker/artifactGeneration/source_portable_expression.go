package artifactgeneration

import (
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourcePortableCompileExpression(evidence brokercontracts.SourceExpression, unit *sourcePortableUnit, declaration *sourcePortableDeclaration, plan *sourcePortablePlan, refs map[string]*sourcePortableDeclaration) (*sourcePortableExpression, error) {
	if !sourcePortableResolvedType(evidence.TypeIdentity) {
		return nil, fmt.Errorf("unsupported portable expression type %s", evidence.TypeIdentity)
	}
	switch evidence.Form {
	case brokercontracts.SourceExpressionFormLiteral:
		return sourcePortableCompileLiteralExpression(evidence)
	case brokercontracts.SourceExpressionFormQualifiedReference:
		return sourcePortableCompileReference(evidence, unit, declaration, plan, refs)
	case brokercontracts.SourceExpressionFormModelOperator:
		return sourcePortableCompileOperator(evidence, unit, declaration, plan, refs)
	default:
		return nil, fmt.Errorf("unsupported source expression form %q", evidence.Form)
	}
}

func sourcePortableCompileLiteralExpression(evidence brokercontracts.SourceExpression) (*sourcePortableExpression, error) {
	if evidence.Value == nil || len(evidence.Operands) != 0 {
		return nil, fmt.Errorf("malformed source literal")
	}
	value, err := sourcePortableLiteral(evidence.TypeIdentity, *evidence.Value)
	if err != nil {
		return nil, err
	}
	return &sourcePortableExpression{form: evidence.Form, typeIdentity: evidence.TypeIdentity, value: value}, nil
}
