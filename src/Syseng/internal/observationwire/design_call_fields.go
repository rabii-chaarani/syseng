package observationwire

import (
	"bytes"
	"encoding/json"
	"errors"
)

func checkOpeningDesignFields(arguments json.RawMessage) error {
	fields, err := ExactJSONFields(arguments, "problemInput", "needsInput", "draft", "simulation")
	if err != nil {
		return err
	}
	if len(fields) != 1 || fields["problemInput"] == nil || !ValidJSONUnicode(arguments) {
		return errors.New("this native design route requires only a problem statement")
	}
	input, err := ExactJSONFields(fields["problemInput"], "text", "supportingMaterialReferences")
	if err != nil {
		return err
	}
	for _, field := range input {
		if bytes.Equal(bytes.TrimSpace(field), []byte("null")) {
			return errors.New("design problem fields cannot be null")
		}
	}
	return checkDesignMaterialReferences(input["supportingMaterialReferences"])
}
