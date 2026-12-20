package gates

import (
	"strings"
	"testing"
)

func TestDuplicateJSONKeysAreScopedToEachObject(t *testing.T) {
	valid := `{"checks":[{"name":"first"},{"name":"second"}]}`
	if err := rejectDuplicateJSONKeys(valid); err != nil {
		t.Fatalf("distinct objects may use the same key: %v", err)
	}

	duplicate := `{"checks":[{"name":"first","\u006eame":"second"}]}`
	err := rejectDuplicateJSONKeys(duplicate)
	if err == nil || !strings.Contains(err.Error(), `duplicate JSON key "name"`) {
		t.Fatalf("expected duplicate key in nested object, got %v", err)
	}
}
