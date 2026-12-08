package modeladapter

import "errors"

func (p *sourceGenerationProjector) declaredResultExpression(definition apiElement) (string, error) {
	var id string
	for _, relationship := range definition.OwnedRelationship {
		member := p.model.byID[relationship.ID]
		if member.Type != "ResultExpressionMembership" {
			continue
		}
		result, err := ownedValueMemberID(member)
		if err != nil {
			return "", err
		}
		if id != "" && id != result {
			return "", errors.New("calculation has multiple declared result expressions")
		}
		id = result
	}
	return id, nil
}

func outputValueID(featureValue, declaredResult string) (string, error) {
	if featureValue == "" {
		return declaredResult, nil
	}
	if declaredResult != "" && declaredResult != featureValue {
		return "", errors.New("output value differs from the declared result expression")
	}
	return featureValue, nil
}
