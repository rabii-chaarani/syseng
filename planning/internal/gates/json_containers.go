package gates

import (
	"encoding/json"
	"fmt"
)

func readJSONArray(decoder *json.Decoder) error {
	for decoder.More() {
		if err := readJSONValue(decoder); err != nil {
			return err
		}
	}
	return closeJSONContainer(decoder, ']', "array")
}

func closeJSONContainer(decoder *json.Decoder, expected json.Delim, kind string) error {
	closing, err := decoder.Token()
	if err != nil || closing != expected {
		return fmt.Errorf("invalid JSON %s", kind)
	}
	return nil
}
