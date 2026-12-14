package observationwire

import (
	"encoding/json"
	"errors"
)

func readObjectFields(decoder *json.Decoder, allowed []string) (map[string]json.RawMessage, error) {
	fields := make(map[string]json.RawMessage)
	for decoder.More() {
		field, err := readObjectFieldName(decoder, allowed)
		if err != nil {
			return nil, err
		}
		if _, ok := fields[field]; ok {
			return nil, duplicateJSONField(field)
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		fields[field] = value
	}
	return fields, nil
}

func readObjectFieldName(decoder *json.Decoder, allowed []string) (string, error) {
	token, err := decoder.Token()
	if err != nil {
		return "", err
	}
	field, ok := token.(string)
	if !ok {
		return "", errors.New("expected JSON object field")
	}
	if err := validateJSONField(field, allowed); err != nil {
		return "", err
	}
	return field, nil
}
