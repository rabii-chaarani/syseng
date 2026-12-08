package observationwire

import (
	"fmt"
	"slices"
)

func validateJSONField(field string, allowed []string) error {
	if !slices.Contains(allowed, field) {
		return fmt.Errorf("unknown or noncanonical JSON field %q", field)
	}
	return nil
}

func duplicateJSONField(field string) error {
	return fmt.Errorf("duplicate JSON field %q", field)
}
