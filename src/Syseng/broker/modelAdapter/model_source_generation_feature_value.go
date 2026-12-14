package modeladapter

import "errors"

func (p *sourceGenerationProjector) featureValue(feature apiElement) (string, error) {
	var valueID string
	for _, relationship := range feature.OwnedRelationship {
		membership := p.model.byID[relationship.ID]
		if membership.Type != "FeatureValue" {
			continue
		}
		member, err := ownedValueMemberID(membership)
		if err != nil {
			return "", err
		}
		if valueID != "" && valueID != member {
			return "", errors.New("feature has multiple FeatureValue expressions")
		}
		valueID = member
	}
	if echo := apiReferenceID(feature.Value); echo != "" && echo != valueID {
		return "", errors.New("feature value differs from its owned FeatureValue")
	}
	return valueID, nil
}
