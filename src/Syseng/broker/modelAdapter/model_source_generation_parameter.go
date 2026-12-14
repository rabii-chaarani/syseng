package modeladapter

import (
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (p *sourceGenerationProjector) sourceParameter(feature apiElement) (contracts.SourceParameter, error) {
	if feature.Name == "" || len(feature.TypedBy) == 0 {
		return contracts.SourceParameter{}, errors.New("parameter identity or type is missing")
	}
	typeName, err := p.model.typeName(feature.TypedBy)
	if err != nil {
		return contracts.SourceParameter{}, err
	}
	lower, upper, err := p.model.inputMultiplicity(feature)
	if err != nil {
		return contracts.SourceParameter{}, err
	}
	parameter := contracts.SourceParameter{
		Name: feature.Name, TypeIdentity: typeName, Lower: int64(lower), IsOrdered: feature.IsOrdered,
		IsUnique: feature.IsUnique == nil || *feature.IsUnique,
	}
	if upper >= 0 {
		value := int64(upper)
		parameter.Upper = &value
	}
	return parameter, nil
}
