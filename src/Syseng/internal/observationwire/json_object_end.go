package observationwire

import (
	"encoding/json"
	"errors"
	"io"
)

func finishJSONObject(decoder *json.Decoder) error {
	if _, err := decoder.Token(); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("JSON object contains trailing values")
		}
		return err
	}
	return nil
}
