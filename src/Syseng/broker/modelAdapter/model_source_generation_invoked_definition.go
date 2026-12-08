package modeladapter

import (
	"fmt"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (p *sourceGenerationProjector) resolveInvocationFunction(expression apiElement, facts *sourceGenerationFacts) (apiElement, error) {
	id, err := p.callableID(expression, isSourceGenerationDefinition)
	if err != nil {
		return apiElement{}, err
	}
	function, err := p.factElement(id, facts)
	if err != nil {
		return apiElement{}, err
	}
	if function.QualifiedName == "" || apiReferenceID(expression.TypedBy) != id {
		return apiElement{}, fmt.Errorf("invocation type does not resolve to called definition %s", id)
	}
	p.addResolvedReference(id, facts)
	return function, nil
}

func sourceInvocationForm(definitionType string) contracts.SourceExpressionForm {
	if definitionType == "CalculationDefinition" {
		return contracts.SourceExpressionFormQualifiedReference
	}
	return contracts.SourceExpressionFormModelOperator
}
