package agentHostProfile

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

func decodeJSONObject(frame []byte) (map[string]any, error) {
	value, err := decodeUniqueJSON(frame)
	if err != nil {
		return nil, err
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil, errors.New("frame must contain a JSON object")
	}
	return object, nil
}

func decodeUniqueJSON(frame []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(frame))
	decoder.UseNumber()
	value, err := decodeUniqueValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("trailing JSON value")
		}
		return nil, err
	}
	return value, nil
}
