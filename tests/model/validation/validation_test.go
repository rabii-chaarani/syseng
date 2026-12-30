package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, e := os.ReadFile("testdata/" + name)
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}

func runCase(t *testing.T, model map[string]string, expected int, args ...string) (string, string) {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"report_sysml_mci.cjs", "UC01_checks.sysml.txt"} {
		b, err := os.ReadFile("../" + name)
		if err != nil {
			t.Fatal(err)
		}
		if err := writeFile(filepath.Join(root, "tests/model", name), b); err != nil {
			t.Fatal(err)
		}
	}
	for name, s := range model {
		if err := writeFile(filepath.Join(root, "model", name), []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	tool := os.Getenv("SYSML")
	if tool == "" {
		tool = "sysml"
	}
	sysml, err := exec.LookPath(tool)
	if err == nil {
		sysml, err = filepath.Abs(sysml)
	}
	if err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, append([]string{"-test.run=^TestValidationProcess$", "--", "--sysml", sysml}, args...)...)
	cmd.Dir = root
	cmd.WaitDelay = time.Second
	if t.Name() == "TestMissingNode" {
		cmd.Env = append(os.Environ(), "PATH=")
	}
	var out, diag bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &diag
	err = cmd.Run()
	if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != expected {
		t.Fatalf("expected %d got %v %s %s", expected, err, out.String(), diag.String())
	}
	for name, want := range model {
		b, err := os.ReadFile(filepath.Join(root, "model", name))
		if err != nil || string(b) != want {
			t.Fatalf("validation changed %s", name)
		}
	}
	return out.String(), diag.String()
}

func TestValidationProcess(t *testing.T) {
	if len(os.Args) > 2 && os.Args[2] == "--" {
		os.Args = os.Args[2:]
		main()
	}
}

func TestCyclomaticThreshold(t *testing.T) {
	for _, n := range []int{9, 10} {
		out, diag := runCase(t, map[string]string{"workflow.sysml": fixture(t, fmt.Sprintf("workflow%d.sysml.txt", n))}, n-9, "--cyclomatic")
		if !strings.Contains(out, fmt.Sprintf("DesignNewSystemWorkflow: %d (", n+1)) || !strings.Contains(out, fmt.Sprintf("UC01 expanded workflow complexity: %d", n+3)) || strings.Count(diag, "error[workflow-complexity]") != n-9 {
			t.Fatal(out, diag)
		}
	}
}
func TestUnsupportedControlFlow(t *testing.T) {
	for _, kind := range []string{"WhileLoopActionUsage", "JoinNode", "SuccessionAsUsage", "unordered routing nodes"} {
		t.Run(kind, func(t *testing.T) {
			_, diag := runCase(t, map[string]string{"workflow.sysml": fixture(t, strings.ReplaceAll(kind, " ", "_")+".sysml.txt")}, 2, "--cyclomatic")
			if !strings.Contains(diag, "unsupported control flow ("+kind+")") {
				t.Fatal(diag)
			}
		})
	}
}

const workflowPath = "behaviour/workflows/workflow.sysml"

func TestMissingNode(t *testing.T) {
	_, diag := runCase(t, map[string]string{workflowPath: fixture(t, "workflow10.sysml.txt")}, 2)
	if !strings.Contains(diag, "Model Complexity Index unavailable for model/"+workflowPath) {
		t.Fatal(diag)
	}
}
func TestMalformedReports(t *testing.T) {
	good := `{"status":"holds","exit":0,"checks":[{"subject":"Self-model check","status":"holds","lines":["Self-model check: 2 elements, 0 violations, 0 unevaluated"]}]}`
	for _, bad := range []string{strings.Replace(good, "[", `[{"status":"holds","subject":"Self-model check"},`, 1), strings.Replace(good, "2 elements", "\xff", 1), strings.Replace(good, "status", "Status", 1), strings.Replace(good, "exit", "Exit", 1), strings.Replace(good, "subject", "Subject", 1), `{"diagnostics":[{}],` + good[1:]} {
		if _, problems, err := (model{}).validationReport([]byte(bad), "", 0); err == nil && len(problems) == 0 {
			t.Fatal("accepted malformed report", bad)
		}
	}
	for _, entry := range []string{`"ComplexityIndex":0`, `"complexityIndex":"49"`, `"complexityIndex":true`, `"complexityIndex":101`, `"complexityIndex":1.5`} {
		if _, _, err := metric([]byte(`{"rating":"simple","extensionVersion":"0.62.0","serverVersion":"0.45.0",` + entry + `}`)); err == nil {
			t.Fatal(entry)
		}
	}
}

func TestExportFailures(t *testing.T) {
	const valid = `[{"@id":"id","@type":"Namespace"}]`
	m := model{root: t.TempDir(), sysml: "sysml", sources: []string{"private.sysml"}}
	path := filepath.Join(m.root, "resolved.json")
	for _, c := range []struct {
		name   string
		status int
		data   string
	}{
		{"nonzero", 1, valid}, {"missing", 0, ""}, {"invalid UTF8", 0, strings.Replace(valid, "Namespace", "\xff", 1)}, {"malformed", 0, "["}, {"empty", 0, "[]"}, {"missing ID", 0, "[{}]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(valid), 0600); err != nil {
				t.Fatal(err)
			}
			_, err := m.exportWith(func(_ time.Duration, _ string, args ...string) ([]byte, string, int, error) {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatal("stale output retained")
				}
				if c.data != "" {
					if err := os.WriteFile(path, []byte(c.data), 0600); err != nil {
						t.Fatal(err)
					}
				}
				return nil, "export failed", c.status, nil
			})
			if err == nil {
				t.Fatal("accepted invalid export")
			}
		})
	}
	_, err := m.exportWith(func(d time.Duration, _ string, args ...string) ([]byte, string, int, error) {
		if d != 300*time.Second {
			t.Fatal(d)
		}
		return nil, "", -1, context.DeadlineExceeded
	})
	if err == nil || err.Error() != "OpenSysML export exceeded 300 seconds." {
		t.Fatal(err)
	}
}
