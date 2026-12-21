package modeladapter

import (
	"encoding/json"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func literalStringMembership(attribute apiElement, byID map[string]apiElement) contracts.CategoryEvidence {
	var valueReference apiReference
	if len(attribute.Value) == 0 || json.Unmarshal(attribute.Value, &valueReference) != nil || valueReference.ID == "" {
		return structureCategory(false, nil)
	}
	expression, ok := byID[valueReference.ID]
	if !ok {
		return structureCategory(false, nil)
	}
	values, complete := literalStringExpression(expression, byID)
	return structureCategory(complete, values)
}
