package gates

import (
	"encoding/json"
	"fmt"
)

func readJSONObject(decoder *json.Decoder) error {
	seen := make(map[string]struct{})
	for decoder.More() {
		if err := readJSONKey(decoder, seen); err != nil {
			return err
		}
		if err := readJSONValue(decoder); err != nil {
			return err
		}
	}
	return closeJSONContainer(decoder, '}', "object")
}

func readJSONKey(decoder *json.Decoder, seen map[string]struct{}) error {
	keyToken, err := decoder.Token()
	if err != nil {
		return err
	}
	key, ok := keyToken.(string)
	if !ok {
		return fmt.Errorf("invalid JSON object key")
	}
	if _, exists := seen[key]; exists {
		return fmt.Errorf("receipt contains duplicate JSON key %q", key)
	}
	seen[key] = struct{}{}
	return nil
}
