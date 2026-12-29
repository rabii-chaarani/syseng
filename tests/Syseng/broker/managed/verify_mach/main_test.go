//go:build darwin && arm64

package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/tests/Syseng/broker/managed/verifyinternal"
)

func TestMachOverlayIncludesTheFiveOriginalReplacements(t *testing.T) {
	root := filepath.Clean("/workspace/project")
	managed := filepath.Join(root, "tests", "Syseng", "broker", "managed")
	overlay := verifyinternal.Overlay(root, managed,
		"initializer", "provision", "launch", "provision_records", "mach")
	if len(overlay.Replace) != 5 {
		t.Fatalf("overlay has %d files, want 5", len(overlay.Replace))
	}
	if got := overlay.Replace[filepath.Join(root, "src", "Syseng", "broker", "mach_test.go")]; got != filepath.Join(managed, "mach.go.txt") {
		t.Fatalf("Mach test overlay source = %q", got)
	}
}

func TestServiceAbsenceRequiresExpectedLaunchctlDiagnostic(t *testing.T) {
	if !serviceAbsentResult(3, "Could not find service \"gui/501/example\"") {
		t.Fatal("recognized missing service was not absent")
	}
	if serviceAbsentResult(0, "Could not find service") {
		t.Fatal("accepted a successful launchctl result as absent")
	}
	if serviceAbsentResult(3, "Operation not permitted") {
		t.Fatal("accepted an unknown launchctl failure as absence")
	}
}

func TestCleanupContextIsIndependentOfCancelledRun(t *testing.T) {
	run, cancel := context.WithCancel(context.Background())
	cancel()
	if run.Err() == nil {
		t.Fatal("run context was not cancelled")
	}
	cleanup, stop := newCleanupContext()
	defer stop()
	if cleanup.Err() != nil {
		t.Fatalf("cleanup context inherited cancellation: %v", cleanup.Err())
	}
}

func TestCleanupErrorsPreservePriorBootoutAndAbsenceFailures(t *testing.T) {
	prior := errors.New("run interrupted")
	bootout := errors.New("bootout failed")
	unconfirmed := errors.New("absence was not confirmed")
	result := combineCleanupErrors(prior, bootout, unconfirmed)
	for _, want := range []error{prior, bootout, unconfirmed} {
		if !errors.Is(result, want) {
			t.Fatalf("combined cleanup error lost %v: %v", want, result)
		}
	}
}

func TestNegativeCaseRequiresConfirmedAbsence(t *testing.T) {
	root := t.TempDir()
	if err := requireMissing(filepath.Join(root, "not-created")); err != nil {
		t.Fatalf("missing output was not absent: %v", err)
	}
	existing := filepath.Join(root, "exists")
	if err := os.WriteFile(existing, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := requireMissing(existing); err == nil {
		t.Fatal("accepted an existing output file")
	}
	parentFile := filepath.Join(root, "file")
	if err := os.WriteFile(parentFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := requireMissing(filepath.Join(parentFile, "child")); err == nil {
		t.Fatal("treated a stat error as confirmed absence")
	}
}

func TestProcessIdentitySplitKeepsFullCommandPath(t *testing.T) {
	uid, parent, command, ok := splitProcessIdentity("  501   42   /private/tmp/role with spaces\n")
	if !ok || uid != "501" || parent != "42" || command != "/private/tmp/role with spaces" {
		t.Fatalf("process identity = (%q, %q, %q, %v)", uid, parent, command, ok)
	}
	if _, _, _, ok := splitProcessIdentity("501 42"); ok {
		t.Fatal("accepted incomplete process identity")
	}
}

func TestInspectStoresUsesIndependentReadOnlyEvidence(t *testing.T) {
	root := t.TempDir()
	for _, store := range []string{"records", "journal", "control"} {
		directory := filepath.Join(root, store)
		if err := os.Mkdir(directory, 0o700); err != nil {
			t.Fatal(err)
		}
		database, err := sql.Open("sqlite", filepath.Join(directory, "state.sqlite"))
		if err != nil {
			t.Fatal(err)
		}
		switch store {
		case "records":
			_, err = database.Exec("CREATE TABLE project_records(record_type TEXT)")
		case "journal":
			_, err = database.Exec("CREATE TABLE first_needs(retained BLOB)")
		case "control":
			_, err = database.Exec("CREATE TABLE activation(spent BLOB, receipt BLOB)")
		}
		if err == nil {
			switch store {
			case "journal":
				_, err = database.Exec("INSERT INTO first_needs VALUES(NULL)")
			case "control":
				_, err = database.Exec("INSERT INTO activation VALUES(NULL, NULL)")
			}
		}
		if err != nil {
			database.Close()
			t.Fatal(err)
		}
		if err := database.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if err := inspectStores(root); err != nil {
		t.Fatalf("empty stores did not satisfy independent readback: %v", err)
	}
	records, err := sql.Open("sqlite", filepath.Join(root, "records", "state.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := records.Exec("INSERT INTO project_records VALUES('design')"); err != nil {
		records.Close()
		t.Fatal(err)
	}
	if err := records.Close(); err != nil {
		t.Fatal(err)
	}
	if err := inspectStores(root); err == nil {
		t.Fatal("accepted a persisted Design record")
	}
}

func TestPlistWriterEscapesValuesAndWritesPrivateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job.plist")
	job := map[string]any{
		"Label":            "local.syseng.q&<tag>",
		"RunAtLoad":        true,
		"Umask":            0o077,
		"ProgramArguments": []any{"/private/tmp/broker", "-test.run=^TestMachBroker$"},
		"EnvironmentVariables": map[string]string{
			"SYSENG_TEST_PROJECT_GIT": "/private/tmp/git",
			"NEGATIVE":                "",
		},
	}
	if err := writePlist(path, job); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("plist mode = %o, want 600", info.Mode().Perm())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "local.syseng.q&amp;&lt;tag&gt;") {
		t.Fatalf("plist did not escape label: %s", data)
	}
	decoder := xml.NewDecoder(strings.NewReader(string(data)))
	for {
		if _, err := decoder.Token(); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
	}
}
