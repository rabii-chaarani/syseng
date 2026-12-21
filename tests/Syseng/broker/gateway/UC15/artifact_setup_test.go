package verification_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const setupModel = `package Plant {
 private import ScalarValues::*;
 port def Wire;
 part def Motor;
 part def Pump {
   attribute folders : String[*] = ("src", "tests");
   attribute modules : String[*] = ();
   part motor : Motor;
   port power : Wire;
 }
 dependency from Pump to Motor;
 part outer { part inner; }
}`

func setupAdapter(t *testing.T, source string) modeladapter.Adapter {
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "model"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "model/entry.sysml"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return modeladapter.Adapter{Scope: bc.EvidenceScope{ProjectId: "project-1", SnapshotId: "pinned"}, SnapshotRoot: root, SysML: "sysml"}
}

var setupSelection = api.ModelSelection{SnapshotKey: "pinned", ModelEntry: "model/entry.sysml"}

func runSetup(t *testing.T, adapter modeladapter.Adapter, call api.AgentCall, denyAt int) (api.WorkflowReply, error) {
	t.Helper()
	return runSetupAttempt(t, adapter, call, denyAt, nil)
}

func runSetupAttempt(t *testing.T, adapter modeladapter.Adapter, call api.AgentCall, denyAt int, change func(*api.AgentDispatch)) (api.WorkflowReply, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	op, fp, err := gateway.BindCatalogCall(call)
	if err != nil {
		t.Fatal(err)
	}
	a := agentAttempt("setup", op)
	a.Operation = op
	a.RequestFingerprint = &fp
	p := storedPolicy(a, true)
	p.RequiredTool = op
	g, host, _, _ := ownerFor(t, a, &bc.ProjectRecordsResult{Policy: &p}, true)
	checks := 0
	fence := scopedFence(func(ctx context.Context, _ api.AgentAttempt, use func(context.Context, bc.StoredAttemptPolicy) error) (bool, error) {
		checks++
		current := p
		if checks == denyAt {
			current.StepPermits = false
		}
		return true, use(ctx, current)
	})
	e := broker.CatalogEndpoint{Enabled: true, Profile: a.ProfileId, Records: g.Records, Policy: fence, ToolAvailable: func(context.Context, string) (bool, error) { return true, nil }}
	dispatch, err := e.ArtifactDispatcher(adapter)
	if err != nil {
		return nil, err
	}
	var got api.WorkflowReply
	admitted := api.AgentDispatch{Attempt: a, Request: call}
	if change != nil {
		change(&admitted)
	}
	err = dispatch(ctx, host, admitted, func(_ context.Context, r api.WorkflowReply) error {
		if got != nil {
			t.Fatal("duplicate publication")
		}
		got = r
		return nil
	})
	return got, err
}

func TestArtifactSetupStructure(t *testing.T) {
	a := setupAdapter(t, setupModel)
	selected := "Plant::Pump"
	q := api.GenerateComponentStructure{Model: setupSelection, IntendedUse: "setup", Selection: &selected}
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "")
	if got, err := runSetup(t, a, q, 0); err == nil || got != nil {
		t.Fatal("disabled setup published", got, err)
	}
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	for _, deny := range []int{1, 2} {
		if got, _ := runSetup(t, a, q, deny); got != nil {
			t.Fatalf("published after denial at %d", deny)
		}
	}
	for _, project := range []string{"other", "project-1"} {
		b := a
		b.Scope.ProjectId = project
		if project == a.Scope.ProjectId {
			b.Scope.SnapshotId = "other"
		}
		if got, err := runSetup(t, b, q, 0); err == nil || got != nil {
			t.Fatal("selection crossed project or revision", got, err)
		}
	}
	for _, mode := range []bool{false, true} {
		if mode {
			q.IntendedUse = "comparison"
		}
		selected = "Plant::Unknown"
		got, err := runSetup(t, a, q, 0)
		if err != nil {
			t.Fatal(err)
		}
		bad := got.(api.ComponentStructureReply)
		if bad.Failure == nil || bad.Structure != nil {
			t.Fatalf("unresolved selection: %+v", bad)
		}
		selected = "Plant::Pump"
		got, err = runSetup(t, a, &q, 0)
		if err != nil {
			t.Fatal(err)
		}
		reply := got.(api.ComponentStructureReply)
		s := reply.Structure
		if reply.Failure != nil || s == nil || s.IntendedUse != q.IntendedUse || !slices.Equal(s.Folders, []string{"src", "tests"}) || len(s.Modules) != 0 || !slices.Equal(s.InternalParts, []string{"motor"}) || !slices.Equal(s.Interfaces, []string{"power"}) || !slices.Equal(s.Dependencies, []string{"Plant::Motor"}) {
			t.Fatalf("unexpected structure: %+v failure: %+v", s, reply.Failure)
		}
	}
}

func TestArtifactSetupScaffold(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	q := api.GenerateScaffold{Model: setupSelection}
	for _, tc := range []struct {
		source string
		paths  []string
	}{
		{"package Broken { part ;", nil},
		{"package Nothing {}", []string{}},
		{setupModel, []string{"outer", "outer/inner"}},
		{"package Changed { part top { part middle {part leaf;}}}", []string{"top", "top/middle", "top/middle/leaf"}},
	} {
		got, err := runSetup(t, setupAdapter(t, tc.source), q, 0)
		if err != nil {
			t.Fatal(err)
		}
		r := got.(api.ScaffoldReply)
		if tc.paths == nil {
			if r.Blocker == nil || r.Scaffold != nil {
				t.Fatal("missing read diagnosis", r)
			}
			continue
		}
		if r.Blocker != nil || r.Scaffold == nil {
			t.Fatalf("expected scaffold: %+v", r)
		}
		var paths []string
		for _, d := range r.Scaffold.Directories {
			paths = append(paths, filepath.ToSlash(filepath.Join(d.Segments...)))
		}
		if !slices.Equal(paths, tc.paths) {
			t.Fatalf("got %v, want %v", paths, tc.paths)
		}
	}
}

func TestArtifactSetupAdmission(t *testing.T) {
	a := setupAdapter(t, contractModel)
	q := api.GenerateSource{Model: setupSelection, TargetLanguage: "Go"}
	for name, change := range map[string]func(*api.AgentDispatch){
		"profile":                   func(d *api.AgentDispatch) { d.Attempt.ProfileId = "foreign" },
		"principal":                 func(d *api.AgentDispatch) { d.Attempt.Caller.PrincipalId = "foreign" },
		"role":                      func(d *api.AgentDispatch) { d.Attempt.Caller.Role = api.CallerRoleEngineer },
		"rebound":                   func(d *api.AgentDispatch) { changed := q; changed.TargetLanguage = "Rust"; d.Request = changed },
		"disabled after enrollment": func(*api.AgentDispatch) { t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "") },
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
			if got, err := runSetupAttempt(t, a, q, 0, change); got != nil || err == nil {
				t.Fatal("invalid setup call admitted", got, err)
			}
		})
	}
}

func TestArtifactSetupIndependentCategories(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	name := "Plant::Pump"
	for usage, category := range map[string]string{"part motor": "internal parts", "port power": "interfaces"} {
		source := strings.Replace(setupModel, usage, strings.Fields(usage)[0], 1)
		got, err := runSetup(t, setupAdapter(t, source), api.GenerateComponentStructure{Model: setupSelection, Selection: &name, IntendedUse: "setup"}, 0)
		if err != nil {
			t.Fatal(err)
		}
		r := got.(api.ComponentStructureReply)
		if r.Structure != nil || r.Failure == nil || !slices.Equal(r.Failure.UnresolvedCategories, []string{category}) {
			t.Errorf("%s: %+v", usage, r.Failure)
		}
	}
}

func TestArtifactSetupExactBeforeAlias(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	a := setupAdapter(t, `part def Pump {
 attribute folders : ScalarValues::String[*] = ();
 attribute modules : ScalarValues::String[*] = ();
 }
 package Plant {
 part def Pump {
 attribute folders : ScalarValues::String[*] = ("sub");
 attribute modules : ScalarValues::String[*] = ();
 }
 }`)
	for key, want := range map[string][]string{"Pump": {}, "Plant::Pump": {"sub"}} {
		got, err := runSetup(t, a, api.GenerateComponentStructure{Model: setupSelection, Selection: &key, IntendedUse: "comparison"}, 0)
		if err != nil {
			t.Fatal(err)
		}
		r := got.(api.ComponentStructureReply)
		if r.Failure != nil || r.Structure == nil || !slices.Equal(r.Structure.Folders, want) {
			t.Errorf("exact %s: structure %+v failure %+v", key, r.Structure, r.Failure)
		}
	}
}
