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
	if fields["problemInput"] == nil || fields["draft"] != nil || fields["simulation"] != nil || !ValidJSONUnicode(arguments) {
		return errors.New("this native design route requires interview input without draft or simulation")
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
	if err := checkDesignMaterialReferences(input["supportingMaterialReferences"]); err != nil {
		return err
	}
	return checkDesignNeedsFields(fields["needsInput"])
}
