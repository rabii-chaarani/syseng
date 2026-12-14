package modeladapter

import (
	"fmt"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (p *sourceGenerationProjector) projectParameters(refs []apiReference, direction string, facts *sourceGenerationFacts) ([]contracts.SourceParameter, []string) {
	parameters := make([]contracts.SourceParameter, 0, len(refs))
	var gaps []string
	for _, ref := range refs {
		parameter, err := p.projectParameter(ref, direction, facts)
		if err != nil {
			gaps = append(gaps, err.Error())
			continue
		}
		parameters = append(parameters, parameter)
	}
	return parameters, gaps
}

func (p *sourceGenerationProjector) projectParameter(ref apiReference, direction string, facts *sourceGenerationFacts) (contracts.SourceParameter, error) {
	feature, err := p.factElement(ref.ID, facts)
	if err != nil {
		return contracts.SourceParameter{}, fmt.Errorf("%s feature: %w", direction, err)
	}
	if feature.Direction != direction && feature.Direction != "inout" {
		return contracts.SourceParameter{}, fmt.Errorf("%s feature has an unsupported direction: %s", direction, feature.QualifiedName)
	}
	p.addTypeReferences(feature.TypedBy, facts)
	parameter, err := p.sourceParameter(feature)
	if err != nil {
		return contracts.SourceParameter{}, fmt.Errorf("%s %s: %w", direction, feature.QualifiedName, err)
	}
	return parameter, nil
}
