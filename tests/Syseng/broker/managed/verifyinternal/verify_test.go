//go:build darwin && arm64

package verifyinternal

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"
)

func TestProvisionAndMachOverlaysMatchPythonMappings(t *testing.T) {
	root := filepath.Clean("/workspace/project")
	managed := filepath.Join(root, "tests", "Syseng", "broker", "managed")
	provision := Overlay(root, managed, "initializer", "provision", "launch", "provision_records")
	want := map[string]string{
		filepath.Join(root, "src", "Syseng", "broker", "initializer_test.go"):                         managed + "/initializer.go.txt",
		filepath.Join(root, "src", "Syseng", "broker", "provision_test.go"):                           managed + "/provision.go.txt",
		filepath.Join(root, "src", "Syseng", "broker", "launch_test.go"):                              managed + "/launch.go.txt",
		filepath.Join(root, "src", "Syseng", "broker", "projectRecords", "provision_records_test.go"): managed + "/provision_records.go.txt",
	}
	if !reflect.DeepEqual(provision.Replace, want) {
		t.Fatalf("provision overlay = %#v, want %#v", provision.Replace, want)
	}
	mach := Overlay(root, managed, "initializer", "provision", "launch", "provision_records", "mach")
	if got := mach.Replace[filepath.Join(root, "src", "Syseng", "broker", "mach_test.go")]; got != managed+"/mach.go.txt" {
		t.Fatalf("Mach test replacement = %q", got)
	}
	if len(mach.Replace) != 5 {
		t.Fatalf("Mach overlay contains %d replacements, want 5", len(mach.Replace))
	}
}

func TestOverlayJSONUsesGoOverlayShape(t *testing.T) {
	spec := Overlay("/repo", "/repo/tests/Syseng/broker/managed", "provision")
	data, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Replace map[string]string
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded.Replace, spec.Replace) {
		t.Fatalf("round trip = %#v, want %#v", decoded.Replace, spec.Replace)
	}
}

func TestEnvironmentOverridesWithoutDuplicateKeys(t *testing.T) {
	got := Environment([]string{"PATH=/bin", "TMPDIR=/tmp", "KEEP=yes"},
		map[string]string{"TMPDIR": "/private/tmp", "SYSENG_TEST_PROJECT_GIT": "/git"})
	want := []string{"PATH=/bin", "KEEP=yes", "SYSENG_TEST_PROJECT_GIT=/git", "TMPDIR=/private/tmp"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Environment = %v, want %v", got, want)
	}
}
