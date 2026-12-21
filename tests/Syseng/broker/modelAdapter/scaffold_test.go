package modeladapter_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	ma "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestScaffoldSubmissionUsesNamedCompositePartContainment(t *testing.T) {
	adapter, selected := scaffoldAdapter(t, `package Layout {
    part def Unit;
    part def Sensor {
        ref part backup : Unit;
    }
    part def Motor {
        part sensor : Sensor;
    }
    part def Car {
        part motor : Motor;
        ref part spare : Unit;
    }
    part car : Car;
}
`)

	got, err := adapter.ScaffoldSubmission(context.Background(), selected)
	if err != nil {
		t.Fatalf("derive scaffold submission: %v", err)
	}
	want := modelvalue.List[facts.ModelledComponent]{
		{ComponentName: "car"},
		{ComponentName: "motor", OwningComponents: modelvalue.List[string]{"car"}},
		{ComponentName: "sensor", OwningComponents: modelvalue.List[string]{"car", "motor"}},
	}
	if got.ReadDiagnostic != nil || got.LayoutDiagnostic != nil || !reflect.DeepEqual(got.Components, want) {
		t.Fatalf("submission = %+v, want components %+v without diagnostics", got, want)
	}
}

func TestScaffoldSubmissionAcceptsEmptyLayout(t *testing.T) {
	adapter, selected := scaffoldAdapter(t, `package Layout {
    part def Unused;
}
`)

	got, err := adapter.ScaffoldSubmission(context.Background(), selected)
	if err != nil {
		t.Fatalf("derive empty scaffold submission: %v", err)
	}
	if got.ReadDiagnostic != nil || got.LayoutDiagnostic != nil || len(got.Components) != 0 {
		t.Fatalf("empty layout = %+v, want empty components without diagnostics", got)
	}
}

func TestScaffoldSubmissionRejectsForeignAndInvalidBoundSelections(t *testing.T) {
	adapter, selected := scaffoldAdapter(t, `package Layout { part def Car; part car : Car; }`)
	selected.Scope.ProjectId = "foreign-project"
	if _, err := adapter.ScaffoldSubmission(context.Background(), selected); err == nil || !strings.Contains(err.Error(), "scope") {
		t.Fatalf("foreign scope error = %v, want scope rejection", err)
	}

	selected = bc.BoundModelSelection{
		Scope:      adapter.Scope,
		ModelEntry: "../outside.sysml",
	}
	if _, err := adapter.ScaffoldSubmission(context.Background(), selected); err == nil {
		t.Fatal("path traversal selection was accepted")
	}
}

func TestScaffoldSubmissionReportsVerifiedEntryReadFailure(t *testing.T) {
	adapter, selected := scaffoldAdapter(t, `package Layout { part def Car; part car : Car; }`)
	entry := filepath.Join(adapter.SnapshotRoot, filepath.FromSlash(selected.ModelEntry))
	if err := os.Remove(entry); err != nil {
		t.Fatal(err)
	}

	got, err := adapter.ScaffoldSubmission(context.Background(), selected)
	if err != nil {
		t.Fatalf("read failure should be returned as scaffold evidence: %v", err)
	}
	if got.ReadDiagnostic == nil || strings.TrimSpace(*got.ReadDiagnostic) == "" || got.LayoutDiagnostic != nil || len(got.Components) != 0 {
		t.Fatalf("read failure submission = %+v, want only a nonempty read diagnostic", got)
	}
}

func TestScaffoldSubmissionRejectsUnsafeAndAmbiguousPortablePaths(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
	}{
		{
			name: "reserved device name",
			body: `package Layout { part def Widget; part CON : Widget; }`,
		},
		{
			name: "case-insensitive sibling collision",
			body: `package Layout {
    part def Unit;
    part def Car { part motor : Unit; part Motor : Unit; }
    part car : Car;
}`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			adapter, selected := scaffoldAdapter(t, test.body)
			got, err := adapter.ScaffoldSubmission(context.Background(), selected)
			if err != nil {
				t.Fatalf("derive layout diagnostic: %v", err)
			}
			if got.ReadDiagnostic != nil || got.LayoutDiagnostic == nil || strings.TrimSpace(*got.LayoutDiagnostic) == "" || len(got.Components) != 0 {
				t.Fatalf("layout refusal = %+v, want only a layout diagnostic", got)
			}
		})
	}
}

func TestScaffoldSubmissionIsDisabledWithoutArtifactSetupFlag(t *testing.T) {
	adapter, selected := scaffoldAdapter(t, `package Layout { part def Car; part car : Car; }`)
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "0")
	if _, err := adapter.ScaffoldSubmission(context.Background(), selected); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("disabled setup error = %v, want flag refusal", err)
	}
}

func scaffoldAdapter(t *testing.T, model string) (ma.Adapter, bc.BoundModelSelection) {
	t.Helper()
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	sysml, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatalf("find pinned OpenSysML CLI: %v", err)
	}
	root := t.TempDir()
	const entry = "model/layout.sysml"
	path := filepath.Join(root, filepath.FromSlash(entry))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(model), 0o600); err != nil {
		t.Fatal(err)
	}
	scope := bc.EvidenceScope{ProjectId: "scaffold-project", SnapshotId: "snapshot-layout"}
	return ma.Adapter{SysML: sysml, Scope: scope, SnapshotRoot: root}, bc.BoundModelSelection{Scope: scope, ModelEntry: entry}
}
