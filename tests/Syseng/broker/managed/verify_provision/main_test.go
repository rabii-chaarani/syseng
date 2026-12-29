//go:build darwin && arm64

package main

import (
	"bytes"
	"errors"
	"flag"
	"reflect"
	"strings"
	"testing"
)

func TestProvisionCommandPreservesOriginalTestSelection(t *testing.T) {
	want := []string{
		"test", "-mod=readonly", "-overlay", "/tmp/overlay.json", "-timeout=180s",
		"-v", "-count=1", "-run", "^Test(Provision|Deployment)",
	}
	if got := testCommand("/tmp/overlay.json", false); !reflect.DeepEqual(got, want) {
		t.Fatalf("testCommand = %v, want %v", got, want)
	}
	want = append(want, "-race")
	if got := testCommand("/tmp/overlay.json", true); !reflect.DeepEqual(got, want) {
		t.Fatalf("race testCommand = %v, want %v", got, want)
	}
}

func TestProvisionHelpAndUsageExitCodes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"--help"}, &stdout, &stderr); !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("help error = %v", err)
	}
	if !strings.Contains(stdout.String(), "Usage of verify_provision") || stderr.Len() != 0 {
		t.Fatalf("help output = %q stderr=%q", stdout.String(), stderr.String())
	}
	if exitCode(flag.ErrHelp) != 0 {
		t.Fatal("help must exit successfully")
	}
	stdout.Reset()
	stderr.Reset()
	err := run([]string{"--unknown"}, &stdout, &stderr)
	if !errors.Is(err, errUsage) || exitCode(err) != 2 {
		t.Fatalf("invalid usage = %v, exit=%d", err, exitCode(err))
	}
	if stdout.Len() != 0 || !strings.Contains(stderr.String(), "flag provided but not defined") {
		t.Fatalf("invalid parser output stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestWrongGoTargetUsesUsageExitStatus(t *testing.T) {
	t.Setenv("GOOS", "windows")
	t.Setenv("GOARCH", "amd64")
	var stdout, stderr bytes.Buffer
	err := run([]string{"--git-dir", t.TempDir()}, &stdout, &stderr)
	if !errors.Is(err, errUsage) || exitCode(err) != 2 {
		t.Fatalf("wrong target error = %v, exit=%d", err, exitCode(err))
	}
	if !strings.Contains(err.Error(), "requires Darwin arm64") {
		t.Fatalf("wrong target diagnostic = %v", err)
	}
}

func TestParseOrder(t *testing.T) {
	var out, diag bytes.Buffer
	if code := exitCode(run([]string{"--race=bad", "--help"}, &out, &diag)); code != 2 || out.Len() != 0 || diag.Len() == 0 {
		t.Fatal(code, out.String(), diag.String())
	}
	t.Setenv("GOOS", "windows")
	dir := t.TempDir()
	if code := exitCode(run([]string{"--git-dir", dir + "/missing"}, &out, &diag)); code != 1 {
		t.Fatal(code)
	}
	t.Setenv("PATH", "")
	if code := exitCode(run([]string{"--git-dir", dir}, &out, &diag)); code != 1 {
		t.Fatal(code)
	}
}
