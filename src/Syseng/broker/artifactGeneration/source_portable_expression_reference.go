package artifactgeneration

import (
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourcePortableCompileReference(evidence brokercontracts.SourceExpression, unit *sourcePortableUnit, declaration *sourcePortableDeclaration, plan *sourcePortablePlan, refs map[string]*sourcePortableDeclaration) (*sourcePortableExpression, error) {
	if evidence.Value == nil || *evidence.Value == "" {
		return nil, fmt.Errorf("qualified source reference is missing its identity")
	}
	if target, declared := plan.symbols[*evidence.Value]; declared {
		return sourcePortableCompileCall(evidence, target, unit, declaration, plan, refs)
	}
	if len(evidence.Operands) != 0 {
		return nil, fmt.Errorf("unresolved qualified definition %s", *evidence.Value)
	}
	parameter, found := sourcePortableLocal(*evidence.Value, declaration)
	if !found {
		return nil, fmt.Errorf("unresolved qualified definition %s", *evidence.Value)
	}
	if parameter.typeIdentity != evidence.TypeIdentity {
		return nil, fmt.Errorf("source parameter reference has the wrong type")
	}
	return &sourcePortableExpression{form: evidence.Form, typeIdentity: evidence.TypeIdentity, local: &parameter}, nil
}
