package agentHostProfile

import (
	"encoding/json"
	"errors"
)

func decodeUniqueValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	delimiter, ok := token.(json.Delim)
	if !ok {
		return token, nil
	}
	return decodeContainer(decoder, delimiter)
}

func decodeContainer(decoder *json.Decoder, delimiter json.Delim) (any, error) {
	switch delimiter {
	case '{':
		return decodeUniqueObject(decoder)
	case '[':
		return decodeUniqueArray(decoder)
	default:
		return nil, errors.New("unexpected JSON delimiter")
	}
}
