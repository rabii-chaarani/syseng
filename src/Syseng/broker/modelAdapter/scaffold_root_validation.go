package modeladapter

import (
	"errors"
	"fmt"
)

func validateScaffoldRoot(element apiElement) error {
	if element.IsComposite == nil {
		return errors.New("top-level PartUsage composition evidence is indeterminate")
	}
	if err := validateScaffoldName(element.Name); err != nil {
		return fmt.Errorf("top-level component %q: %w", element.QualifiedName, err)
	}
	return nil
}
