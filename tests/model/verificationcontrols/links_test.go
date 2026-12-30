package verificationcontrols

import (
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"

	"fmt"

	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestStage9Links(t *testing.T) {
	definition := regexp.MustCompile(`^\s*verification\s+def\s+<'([^']+)'>`)
	paths, err := filepath.Glob("../../../model/verification/*.sysml")
	if err != nil {
		t.Fatal(err)
	}
	definitions := map[string]string{}
	for _, path := range paths {
		for i, line := range strings.Split(solver.Read(t, path), "\n") {
			m := definition.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			if _, ok := definitions[m[1]]; ok {
				t.Fatalf("duplicate definition %s", m[1])
			}
			definitions[m[1]] = fmt.Sprintf("../model/verification/%s#L%d", filepath.Base(path), i+1)
		}
	}
	if len(definitions) != 63 {
		t.Fatalf("got %d definitions, want 63", len(definitions))
	}
	link := regexp.MustCompile("^\\[(`?)(VC-UC[\\w-]+)(`?)\\]\\(([^)]+)\\)$")
	for _, line := range strings.Split(solver.Read(t, "../../../docs/stage-9-verification.md"), "\n") {
		if !strings.Contains(line, "|") {
			continue
		}
		cell, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "|"), "|")
		if !strings.Contains(cell, "VC-UC") {
			continue
		}
		m := link.FindStringSubmatch(strings.TrimSpace(cell))
		if m == nil || m[1] != m[3] {
			t.Fatalf("invalid case link %q", cell)
		}
		want, ok := definitions[m[2]]
		if !ok {
			t.Fatalf("duplicate or unknown link %s", m[2])
		}
		delete(definitions, m[2])
		t.Run(m[2], func(t *testing.T) {
			if m[4] != want {
				t.Errorf("got %s, want %s", m[4], want)
			}
		})
	}
	if len(definitions) > 0 {
		t.Errorf("missing links %v", definitions)
	}
}
