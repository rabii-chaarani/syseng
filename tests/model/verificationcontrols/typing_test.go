package verificationcontrols

import (
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"

	"bytes"
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestItemTyping(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	var sources []string
	err = filepath.WalkDir(filepath.Join(root, "model"), func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".sysml") {
			sources = append(sources, path)
		}
		return err
	})
	if err != nil || len(sources) == 0 {
		t.Fatalf("read model files: %v (%d files)", err, len(sources))
	}
	slices.Sort(sources)
	args := []string{"-no-record-cache", "-validate", "-warnings-as-errors", "-self-check-package", "SysengRules", "tests/model/UC01_checks.sysml.txt"}
	args = append(append(args, sources...), "-")
	tool := os.Getenv("SYSML")
	if tool == "" {
		tool = "sysml"
	}
	for _, c := range []struct {
		name     string
		code     int
		messages []string
	}{
		{"valid", 0, []string{"0 violations, 0 unevaluated"}},
		{"bare", 1, []string{"error[self-check-rule]", "ItemTypingFixture::BarePort::bareInput", "ItemTypingFixture::genericItem", "ItemTypingFixture::inheritBare::request"}},
		{"unknown", 2, []string{"error[unresolved]", "MissingPayloadType"}},
		{"incompatible", 2, []string{"[bound-feature-types]"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, tool, args...)
			cmd.Dir = root
			cmd.Stdin = strings.NewReader(solver.Read(t, "testdata/"+c.name+".sysml"))
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			output := string(out) + stderr.String()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != c.code {
				t.Fatalf("expected exit %d, got %v\n%s", c.code, err, output)
			}
			if c.code == 0 && (strings.Contains(output, "error[") || strings.Contains(output, "warning[")) {
				t.Fatal(output)
			}
			for _, msg := range c.messages {
				if !strings.Contains(output, msg) {
					t.Errorf("missing %q in %s", msg, output)
				}
			}
		})
	}
}
