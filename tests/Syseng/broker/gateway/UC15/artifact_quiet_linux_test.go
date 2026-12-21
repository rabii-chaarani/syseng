package verification_test

import (
	"os"
	"path/filepath"
	"testing"

	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestArtifactQuiet(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	for _, mode := range []string{"setup", "comparison"} {
		for _, name := range []string{"Plant::Pump", "Plant::Absent"} {
			t.Run(mode+"/"+name, func(t *testing.T) {
				q := api.GenerateComponentStructure{Model: setupSelection, Selection: &name, IntendedUse: facts.StructureUse(mode)}
				r := observeArtifact(t, setupModel, q, 0).(api.ComponentStructureReply)
				if (r.Structure != nil) != (name == "Plant::Pump") || (r.Failure != nil) != (name == "Plant::Absent") {
					t.Fatal("unexpected outcome", r)
				}
			})
		}
	}
	t.Run("denied publication", func(t *testing.T) { observeArtifact(t, setupModel, api.GenerateScaffold{Model: setupSelection}, 2) })
	t.Run("scaffold", func(t *testing.T) {
		r := observeArtifact(t, setupModel, api.GenerateScaffold{Model: setupSelection}, 0).(api.ScaffoldReply)
		if r.Scaffold == nil {
			t.Fatal("no scaffold", r)
		}
	})
}

func observeArtifact(t *testing.T, model string, q api.AgentCall, deny int) api.WorkflowReply {
	t.Helper()
	a := setupAdapter(t, model)
	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "inventory"), []byte("different"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(repo)
	modelEvents, repoEvents := watchSetupTree(t, a.SnapshotRoot), watchSetupTree(t, repo)
	got, err := runSetup(t, a, q, deny)
	if m, r := modelEvents(), repoEvents(); m != 0 || r != 0 {
		t.Fatalf("writes on model %#x or repository %#x", m, r)
	}
	if deny == 0 && (err != nil || got == nil) || deny != 0 && (err == nil || got != nil) {
		t.Fatalf("unexpected result %v, %v", got, err)
	}
	return got
}

func TestArtifactQuietContracts(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	q := api.GenerateSource{Model: setupSelection, TargetLanguage: "Go"}
	for _, deny := range []int{1, 2, 0} {
		got := observeArtifact(t, contractModel, q, deny)
		if deny == 0 && len(got.(api.SourceGenerationReply).Files) != 1 {
			t.Fatal("missing contract", got)
		}
	}
	got := observeArtifact(t, "package Api { action def main; }", q, 0).(api.SourceGenerationReply)
	if len(got.Files) != 0 || len(got.Blockers) == 0 {
		t.Fatal("unexpected behavior delivery", got)
	}
}
