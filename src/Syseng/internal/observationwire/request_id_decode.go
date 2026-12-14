package observationwire

import (
	"bytes"
	"encoding/json"
	"errors"
	"unicode/utf8"
)

var errInvalidRequestID = errors.New("invalid native dispatch request ID")

func DecodeCanonicalRequestID(raw json.RawMessage) (any, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || !utf8.Valid(raw) {
		return nil, errInvalidRequestID
	}
	if raw[0] == '"' {
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, errInvalidRequestID
		}
		return canonicalRequestID(raw, value)
	}
	var value int64
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, errInvalidRequestID
	}
	return canonicalRequestID(raw, value)
}

func canonicalRequestID(raw json.RawMessage, value any) (any, error) {
	canonical, err := json.Marshal(value)
	if err != nil || !bytes.Equal(canonical, raw) {
		return nil, errInvalidRequestID
	}
	return value, nil
}
