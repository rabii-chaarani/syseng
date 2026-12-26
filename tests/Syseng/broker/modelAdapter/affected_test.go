package modeladapter_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	ma "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestAffectedWork(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	tool, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	scratch := t.TempDir()
	t.Setenv("TMPDIR", scratch)
	t.Cleanup(func() {
		if files, err := os.ReadDir(scratch); err != nil || len(files) != 0 {
			t.Errorf("draft inspection left temporary files: %v, %v", files, err)
		}
	})
	const path = "model/system.sysml"
	if err := os.Mkdir(filepath.Join(root, "model"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, path), []byte("package Example { part def Base; }"), 0600); err != nil {
		t.Fatal(err)
	}
	base := bc.BoundModelSelection{Scope: bc.EvidenceScope{ProjectId: "p", SnapshotId: "s"}, ModelEntry: path}
	a := ma.Adapter{SysML: tool, Scope: base.Scope, SnapshotRoot: root}
	old := []bc.SourceFile{{Path: path, Contents: "package Example { part def Removed; part def Pump; }"}}
	next := []bc.SourceFile{{Path: path, Contents: "package Example { part def Pump { part rotor; } }"}}
	digest := func(files []bc.SourceFile) string {
		b, _ := json.Marshal(files)
		return fmt.Sprintf("%x", sha256.Sum256(b))
	}
	rev := api.UC01RevisionBinding{StageName: "Design", RevisionKey: "prior", Fingerprint: digest(old)}
	input := api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "read", Fingerprint: "input"}
	extra := api.UC01RevisionBinding{StageName: "Tests", RevisionKey: "unread", Fingerprint: "other"}
	exchange := bc.EvidenceExchange{InvocationId: "inv", RequestId: "inspect"}
	read := bc.UC01DraftReadSet{Base: base, Request: bc.UC01DraftPreparationRead{Exchange: bc.EvidenceExchange{InvocationId: "inv", RequestId: "records"}, StageName: "Design"}, CurrentStage: "Design", Schedule: &bc.UC01DraftStageSchedule{EffectiveOrder: []string{"Needs", "Tests", "Design", "Final validation"}, FinalStage: "Final validation", PendingStages: []string{"Design"}}, Predecessor: &rev, ApprovedInputs: []api.UC01RevisionBinding{extra, input}}
	source := bc.UC01WorkingDraftSource{Revision: rev, Base: base, Overlay: old, ObservedInputs: []api.UC01RevisionBinding{input}}
	call := bc.ModelEvidenceCall{Operation: bc.ModelEvidenceOperationInspectDraftEdit, Exchange: &exchange, Scope: base.Scope, ModelEntry: path, Draft: next, DraftReadSet: &read, DraftPredecessor: &source}
	incomplete := false
	resolve := func(_ context.Context, candidate bc.UC01DraftCandidate, elements []ma.DraftElement) (ma.DraftInventory, error) {
		inventory := ma.DraftInventory{Candidate: candidate, Elements: map[string]ma.DraftElementInventory{}, ReadInputs: []api.UC01RevisionBinding{input}}
		for _, element := range elements {
			slice, pattern := "pump", "part"
			if element.QualifiedName == "Example::Removed" {
				slice, pattern = "removed", "retired"
			}
			if incomplete && slice == "removed" {
				continue
			}
			inventory.Elements[element.ID] = ma.DraftElementInventory{Fingerprint: element.Fingerprint, ModelElements: []string{element.ID}, ModelingPatterns: []string{pattern}, Slices: []api.UC01ArtifactSlice{{SliceId: slice, ModelPart: api.UC01ModelPartArchitectureAndInterfaces}}}
		}
		return inventory, nil
	}
	result := a.InspectDraftEdit(t.Context(), call, resolve)
	if result.Blocker != nil {
		t.Fatal(*result.Blocker)
	}
	work := result.AffectedDraft
	if work == nil || work.Candidate.Fingerprint != digest(next) || !slices.Contains(work.ModelElements, "Example__Removed") || !slices.Contains(work.ModelElements, "Example__Pump") || slices.Contains(work.ModelElements, "Example__Base") || !slices.Contains(work.ModelingPatterns, "retired") || !slices.Contains(work.TouchedSlices, "removed") || len(work.CandidateSlices) != 1 || work.CandidateSlices[0].SliceId != "pump" || !slices.Equal(work.ReadInputs, []api.UC01RevisionBinding{input}) {
		t.Fatalf("%+v", work)
	}
	deny := func() {
		t.Helper()
		r := a.InspectDraftEdit(t.Context(), call, resolve)
		if r.AffectedDraft != nil || r.Blocker == nil {
			t.Fatal("unverified inventory accepted")
		}
	}
	read.ApprovedInputs[1].RevisionKey = "replacement"
	deny() // retained input is stale in the current approved snapshot
	read.ApprovedInputs[1] = input
	incomplete = true
	deny()
	incomplete = false
	source.Overlay[0].Contents += " "
	deny()
	call.DraftPredecessor = nil
	deny()
	read.Predecessor = nil
	call.Draft = next
	initial := a.InspectDraftEdit(t.Context(), call, resolve)
	if initial.AffectedDraft == nil || !slices.Contains(initial.AffectedDraft.ModelElements, "Example__Base") {
		t.Fatalf("missing base removal %+v", initial)
	}
}
