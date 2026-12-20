package tasksubtasks

import "testing"

// generateExample keeps the scope fixtures focused on the parent definition.
func generateExample(t *testing.T, sources ...Source) map[string][]Step {
	t.Helper()
	groups, err := Generate(sources)
	if err != nil {
		t.Fatal(err)
	}
	return groups
}
