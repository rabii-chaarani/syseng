package observationwire

import (
	"encoding/json"
	"errors"
)

func checkDesignMaterialReferences(raw json.RawMessage) error {
	if raw == nil {
		return nil
	}
	var refs []*string
	if err := json.Unmarshal(raw, &refs); err != nil {
		return err
	}
	for _, ref := range refs {
		if ref == nil {
			return errors.New("design material references must be strings")
		}
	}
	return nil
}
