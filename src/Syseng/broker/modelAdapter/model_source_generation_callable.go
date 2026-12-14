package modeladapter

import "errors"

func (p *sourceGenerationProjector) callableID(expression apiElement, matches func(apiElement) bool) (string, error) {
	if expression.Function.ID != "" {
		return expression.Function.ID, nil
	}
	var id string
	for _, relationship := range expression.OwnedRelationship {
		memberID := p.model.byID[relationship.ID].MemberElement.ID
		if !matches(p.model.byID[memberID]) {
			continue
		}
		if id != "" && id != memberID {
			return "", errors.New("callable membership has conflicting functions")
		}
		id = memberID
	}
	if id == "" {
		return "", errors.New("expression has no resolved callable")
	}
	return id, nil
}
