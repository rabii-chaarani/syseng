package modeladapter

import (
	"encoding/json"
	"errors"
)

func ownedValueMemberID(membership apiElement) (string, error) {
	id := membership.OwnedMemberElement.ID
	if id == "" {
		return "", errors.New("value membership has no owned expression")
	}
	for _, echo := range []string{membership.MemberElement.ID, membership.MemberElementID, apiReferenceID(membership.Value)} {
		if echo != "" && echo != id {
			return "", errors.New("value membership references disagree")
		}
	}
	return id, nil
}

func apiReferenceID(value json.RawMessage) string {
	references, err := apiReferences(value)
	if err != nil || len(references) != 1 {
		return ""
	}
	return references[0].ID
}
