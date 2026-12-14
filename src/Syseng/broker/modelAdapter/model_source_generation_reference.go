package modeladapter

import (
	"fmt"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (p *sourceGenerationProjector) projectFeatureReference(element apiElement, expectedType string, facts *sourceGenerationFacts) (contracts.SourceExpression, error) {
	referent, err := p.factElement(element.Referent.ID, facts)
	if err != nil {
		return contracts.SourceExpression{}, fmt.Errorf("resolve feature reference: %w", err)
	}
	if referent.QualifiedName == "" {
		facts.unresolved[referent.ID] = struct{}{}
		return contracts.SourceExpression{}, fmt.Errorf("feature reference %s has no qualified identity", referent.ID)
	}
	typeName, err := p.model.typeName(referent.TypedBy)
	if err != nil {
		return contracts.SourceExpression{}, fmt.Errorf("resolve referent type: %w", err)
	}
	if err := requireSourceType(typeName, expectedType); err != nil {
		return contracts.SourceExpression{}, err
	}
	if p.containingDefinition(referent.ID).ID != facts.definitionID {
		p.addResolvedReference(referent.ID, facts)
	}
	p.addTypeReferences(referent.TypedBy, facts)
	return contracts.SourceExpression{
		Form: contracts.SourceExpressionFormQualifiedReference, Value: stringPointer(referent.QualifiedName), TypeIdentity: typeName,
		Operands: []contracts.SourceExpression{},
	}, nil
}
