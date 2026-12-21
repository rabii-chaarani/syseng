package modeladapter

import "fmt"

func validateScaffoldUsage(usage apiElement) error {
	if usage.ID == "" || usage.Type != "PartUsage" || usage.IsLibraryElement {
		return fmt.Errorf("component ownership refers to a non-model PartUsage")
	}
	if err := validateScaffoldName(usage.Name); err != nil {
		return fmt.Errorf("component %q: %w", usage.QualifiedName, err)
	}
	if usage.IsComposite == nil {
		return fmt.Errorf("component %q has indeterminate composition evidence", usage.QualifiedName)
	}
	return nil
}
