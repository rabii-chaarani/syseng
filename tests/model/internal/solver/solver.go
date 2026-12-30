package solver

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
	"regexp"
	"strings"
	"testing"
	"time"
)

type Pin struct{ Name, Value string }
type Check struct {
	Subject, Status string
	Lines           []string
	Values          []Pin
}
type Report struct {
	Output              []string
	Exit                *int
	Diagnostics, Errors []json.RawMessage
	Checks              []Check
}

func RunInputs(t *testing.T, source string, flags, inputs []string) (Report, int) {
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
	r, err := DecodeReport(stdout)
	if err != nil {
		t.Fatalf("sysml exited %d: %v\n%s\n%s", exit, err, stdout, stderr.String())
	}
	return r, exit
}

func DecodeReport(data []byte) (Report, error) {
	var r Report
	err := json.Unmarshal(data, &r)
	return r, err
}

func RequireChecks(t *testing.T, r Report, code, count int) []Check {
	t.Helper()
	if code != 0 || r.Exit == nil || *r.Exit != 0 || len(r.Diagnostics)+len(r.Errors) != 0 || len(r.Checks) != count {
		t.Fatalf("sysml exit %d, checks %d of %d, diagnostics %s errors %s", code, len(r.Checks), count, r.Diagnostics, r.Errors)
	}
	for _, c := range r.Checks {
		if c.Status != "holds" {
			t.Fatalf("%s: %s", c.Subject, c.Status)
		}
	}
	return r.Checks
}

func Read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func Pins(c Check) map[string]string {
	pins := map[string]string{}
	for _, p := range c.Values {
		pins[p.Name] = p.Value
	}
	return pins
}

var Token = regexp.MustCompile(`token \d+@(\w+)`)
