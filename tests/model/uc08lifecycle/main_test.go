package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const sysmlVersionOutputEnv = "SYSENG_UC08_TEST_SYSML_VERSION_OUTPUT"

func init() {
	if output, ok := os.LookupEnv(sysmlVersionOutputEnv); ok {
		fmt.Print(output)
		os.Exit(0)
	}
}

func TestCheckSysMLVersionRequiresExactVersionLine(t *testing.T) {
	t.Setenv(sysmlVersionOutputEnv, "sysml v0.13.01\nbuild metadata\n")
	err := checkSysMLVersion(os.Args[0])
	if err == nil {
		t.Fatal("accepted a newer OpenSysML version with the pinned version as a prefix")
	}
	if !strings.Contains(err.Error(), "must be pinned to "+pinnedSysMLVersion) {
		t.Fatalf("wrong version rejection: %v", err)
	}
}

func TestCheckSysMLVersionAllowsBuildMetadataAfterPinnedLine(t *testing.T) {
	t.Setenv(sysmlVersionOutputEnv, "sysml v0.13.0\nbuild metadata\n")
	if err := checkSysMLVersion(os.Args[0]); err != nil {
		t.Fatalf("rejected build metadata after the pinned version line: %v", err)
	}
}

func TestFailureDetailsKeepsStderrAndRawReport(t *testing.T) {
	report := sysmlReport{
		Diagnostics: []diagnostic{{Message: "structured diagnostic"}},
		Checks:      []checkResult{{Subject: "UC08::check", Status: "fails", Lines: []string{"check failed"}}},
		Errors:      json.RawMessage(`{"raw":"report capture"}`),
	}
	got := failureDetails(report, "native stderr")
	for _, want := range []string{"structured diagnostic", "check failed", `{"raw":"report capture"}`, "native stderr"} {
		if !strings.Contains(got, want) {
			t.Errorf("failure details omitted %q: %s", want, got)
		}
	}
}

func TestMatchesOpenSysMLSequenceRepresentations(t *testing.T) {
	for _, got := range []any{nil, []any{}} {
		if !matches(got, []string{}) {
			t.Fatalf("empty sequence did not match %#v", got)
		}
	}
	if !matches("begin", []string{"begin"}) || !matches([]any{"begin", "finish"}, []string{"begin", "finish"}) {
		t.Fatal("scalar and ordered sequence values must match their expected observations")
	}
}

func TestWriteEvidenceRetainsNativeInvocation(t *testing.T) {
	dir := t.TempDir()
	fixture := "package UC08Fixture {}"
	result := invocation{stdout: "native stdout", stderr: "native stderr", exitCode: 2}
	if err := writeEvidence(dir, "drive", "/opt/sysml", []string{"-trace"}, fixture, result); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "uc08-lifecycle-drive-*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("expected one evidence file, got %d", len(files))
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	var got evidenceRecord
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256([]byte(fixture))
	if got.Executable != "/opt/sysml" || !reflect.DeepEqual(got.Command, []string{"/opt/sysml", "-trace"}) || got.Fixture != fixture || got.FixtureSHA256 != fmt.Sprintf("%x", hash) || got.Exit != 2 || got.Stdout != result.stdout || got.Stderr != result.stderr {
		t.Fatalf("native invocation evidence was not retained: %#v", got)
	}
}
