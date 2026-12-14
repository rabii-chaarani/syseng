package discovery

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

func manifestFields(data []byte) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	var fields map[string]json.RawMessage
	if err := decoder.Decode(&fields); err != nil {
		return nil, err
	}
	if fields == nil {
		return nil, fmt.Errorf("manifest must be an object")
	}
	err := decoder.Decode(new(any))
	if err == nil {
		return nil, fmt.Errorf("trailing JSON value")
	}
	if !errors.Is(err, io.EOF) {
		return nil, err
	}
	return fields, nil
}
