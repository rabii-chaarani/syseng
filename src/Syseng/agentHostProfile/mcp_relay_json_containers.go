package agentHostProfile

import (
	"encoding/json"
	"fmt"
)

func decodeUniqueObject(decoder *json.Decoder) (map[string]any, error) {
	object := make(map[string]any)
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key := keyToken.(string)
		if _, exists := object[key]; exists {
			return nil, fmt.Errorf("duplicate JSON object key %q", key)
		}
		value, err := decodeUniqueValue(decoder)
		if err != nil {
			return nil, err
		}
		object[key] = value
	}
	_, err := decoder.Token()
	return object, err
}

func decodeUniqueArray(decoder *json.Decoder) ([]any, error) {
	var array []any
	for decoder.More() {
		value, err := decodeUniqueValue(decoder)
		if err != nil {
			return nil, err
		}
		array = append(array, value)
	}
	_, err := decoder.Token()
	return array, err
}
