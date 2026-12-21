package modeladapter

import "fmt"

func compositeScaffoldChild(child apiElement) (bool, error) {
	if child.IsComposite == nil {
		return false, fmt.Errorf("effective PartUsage %q has indeterminate composition evidence", child.QualifiedName)
	}
	if !*child.IsComposite {
		return false, nil
	}
	if child.Name == "" {
		return false, fmt.Errorf("composite PartUsage %q has no name", child.QualifiedName)
	}
	return true, nil
}
