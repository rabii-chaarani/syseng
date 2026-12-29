package verificationcontrols

import (
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"

	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Bind the controlled responses to the current model's provider sites only.
func agreementInputs(t *testing.T) []string {
	t.Helper()
	inputs, providers := modelExcept(t, "behaviour/workflows/UC01/simulations/UC01_early_observations.sysml")
	var bindings map[string]string
	if err := json.Unmarshal([]byte(solver.Read(t, "testdata/providers.json")), &bindings); err != nil || len(bindings) != 6 {
		t.Fatalf("provider bindings: %v", err)
	}
	source := solver.Read(t, providers)
	for marker, response := range bindings {
		if strings.Count(source, marker) != 1 {
			t.Fatalf("expected one provider site for %s", marker)
		}
		source = strings.Replace(source, marker, marker+response, 1)
	}
	bound := filepath.Join(t.TempDir(), filepath.Base(providers))
	if err := os.WriteFile(bound, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return append(inputs, "UC01_workflow_fixtures.sysml", bound)
}

func modelExcept(t *testing.T, pathToReplace string) ([]string, string) {
	t.Helper()
	model, err := filepath.Abs("../../../model")
	if err != nil {
		t.Fatal(err)
	}
	providers := filepath.Join(model, pathToReplace)
	var inputs []string
	err = filepath.WalkDir(model, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".sysml") && path != providers {
			inputs = append(inputs, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return inputs, providers
}
