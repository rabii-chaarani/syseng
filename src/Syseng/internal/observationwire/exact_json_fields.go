package observationwire

import (
	"bytes"
	"encoding/json"
	"errors"
)

func ExactJSONFields(data []byte, allowed ...string) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := openJSONObject(decoder); err != nil {
		return nil, err
	}
	fields, err := readObjectFields(decoder, allowed)
	if err != nil {
		return nil, err
	}
	if err := finishJSONObject(decoder); err != nil {
		return nil, err
	}
	return fields, nil
}

func openJSONObject(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	if token != json.Delim('{') {
		return errors.New("JSON value must be an object")
	}
	return nil
}
