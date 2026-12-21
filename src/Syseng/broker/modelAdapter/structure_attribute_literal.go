package modeladapter

import "encoding/json"

func literalStringValue(element apiElement) (string, bool) {
	var value string
	if len(element.Value) == 0 || json.Unmarshal(element.Value, &value) != nil {
		return "", false
	}
	return value, true
}
