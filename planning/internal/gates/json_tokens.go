package gates

import (
	"encoding/json"
	"fmt"
	"strings"
)

func rejectDuplicateJSONKeys(contents string) error {
	decoder := json.NewDecoder(strings.NewReader(contents))
	if err := readJSONValue(decoder); err != nil {
		return fmt.Errorf("invalid JSON receipt: %w", err)
	}
	_, err := decoder.Token()
	return validateJSONEnd(err)
}

func readJSONValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	switch delimiter := token.(type) {
	case json.Delim:
		return readJSONContainer(decoder, delimiter)
	default:
		return nil
	}
}

func readJSONContainer(decoder *json.Decoder, delimiter json.Delim) error {
	switch delimiter {
	case '{':
		return readJSONObject(decoder)
	case '[':
		return readJSONArray(decoder)
	default:
		return fmt.Errorf("unexpected JSON delimiter %q", delimiter)
	}
}
