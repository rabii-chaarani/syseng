package verificationcontrols

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type pin struct{ Name, Value string }
type check struct {
	Subject, Status string
	Lines           []string
	Values          []pin
}
type report struct {
	Output              []string
	Exit                *int
	Diagnostics, Errors []json.RawMessage
	Checks              []check
}

func run(t *testing.T, source string, flags ...string) (report, int) {
	t.Helper()
	return execute(t, source, flags, nil)
}

func execute(t *testing.T, source string, flags, extra []string) (report, int) {
	t.Helper()
	return runInputs(t, source, flags, append([]string{"../../model"}, extra...))
}
func runInputs(t *testing.T, source string, flags, inputs []string) (report, int) {
	t.Helper()
	base, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	args := append([]string{"-no-record-cache", "-warnings-as-errors", "-format", "json"}, flags...)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	for _, input := range inputs {
		if !filepath.IsAbs(input) {
			input = filepath.Join(base, input)
		}
		args = append(args, input)
	}
	tool := os.Getenv("SYSML")
	if tool == "" {
		tool = "sysml"
	}
	cmd := exec.CommandContext(ctx, tool, append(args, "-")...)
	cmd.Dir = filepath.Join(base, "../..")
	cmd.Stdin = strings.NewReader(source)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	var failure *exec.ExitError
	if ctx.Err() != nil || (err != nil && !errors.As(err, &failure)) {
		t.Fatalf("sysml %v: %v %s", args, err, stderr.String())
	}
	exit := cmd.ProcessState.ExitCode()
	if dir := os.Getenv("SYSENG_VERIFICATION_EVIDENCE_DIR"); dir != "" {
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(cmd.Dir, dir)
		}
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		file, err := os.CreateTemp(dir, "verification-*.json")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		path := cmd.Path
		if !filepath.IsAbs(path) {
			path = filepath.Join(cmd.Dir, path)
		}
		exe, err := filepath.EvalSymlinks(path)
		if err != nil {
			t.Fatal(err)
		}
		err = json.NewEncoder(file).Encode(map[string]any{"command": cmd.Args, "executable": exe, "fixture": source, "fixture_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(source))), "exit": exit, "stdout": string(stdout), "stderr": stderr.String()})
		if err != nil {
			t.Fatal(err)
		}
	}
	r, err := decodeReport(stdout)
	if err != nil {
		t.Fatalf("sysml exited %d: %v\n%s\n%s", exit, err, stdout, stderr.String())
	}
	return r, exit
}

func decodeReport(data []byte) (report, error) {
	var r report
	err := json.Unmarshal(data, &r)
	return r, err
}

func verify(r report, exit int, procedure, verdict string) error {
	want, ok := map[string]struct {
		status string
		code   int
	}{"pass": {"holds", 0}, "fail": {"fails", 1}, "inconclusive": {"unresolved", 2}}[verdict]
	if r.Exit == nil {
		return fmt.Errorf("%s missing report exit", procedure)
	}
	if !ok || *r.Exit != want.code || exit != want.code || len(r.Diagnostics)+len(r.Errors) != 0 || len(r.Checks) != 1 {
		return fmt.Errorf("%s expected %s (%s, exit %d), got process %d, report %d, checks %d, diagnostics %s errors %s", procedure, verdict, want.status, want.code, exit, *r.Exit, len(r.Checks), r.Diagnostics, r.Errors)
	}
	c := r.Checks[0]
	name, _, _ := strings.Cut(c.Subject, "(")
	var values []string
	for _, p := range c.Values {
		if p.Name == "verdict" {
			values = append(values, p.Value)
		}
	}
	if name != procedure || c.Status != want.status || len(values) != 1 || values[0] != "[VerdictKind::"+verdict+"]" {
		return fmt.Errorf("%s expected %s (%s), got %s %s %v", procedure, verdict, want.status, name, c.Status, values)
	}
	return nil
}
