package modeladapter_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	ma "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestApprovedSources(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	tool, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	const entry = "model/system.sysml"
	if err := os.Mkdir(filepath.Join(root, "model"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, entry), []byte("package EngineFixture { part def Engine; }"), 0600); err != nil {
		t.Fatal(err)
	}
	base := bc.BoundModelSelection{Scope: bc.EvidenceScope{ProjectId: "p", SnapshotId: "s"}, ModelEntry: entry}
	worker := ma.Adapter{SysML: tool, Scope: base.Scope, SnapshotRoot: root}
	source := func(stage, path, text string) bc.UC01WorkingDraftSource {
		overlay := []bc.SourceFile{{Path: path, Contents: text}}
		data, _ := json.Marshal(overlay)
		return bc.UC01WorkingDraftSource{Base: base, Revision: api.UC01RevisionBinding{StageName: stage, RevisionKey: "rev-" + stage, Fingerprint: fmt.Sprintf("%x", sha256.Sum256(data))}, Overlay: overlay}
	}
	needs := source("Needs", "model/needs.sysml", "package Needs { part def Operator; }")
	useCase := source("Use cases", "model/use.sysml", "package Scenarios { use case def Alert { subject system : EngineFixture::Engine; actor operator : Needs::Operator; } }")
	useCase.ObservedInputs = []api.UC01RevisionBinding{needs.Revision}
	check := func(a ma.Adapter) bool {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		requests := make(chan bc.ModelEvidenceCall)
		results := make(chan bc.ModelEvidenceResult)
		go a.Run(ctx, bc.ModelEvidencePort{Request: requests, Result: results})
		x := bc.EvidenceExchange{InvocationId: "inv", RequestId: "check"}
		reg := bc.UC01DraftValidationRegistration{Exchange: bc.EvidenceExchange{InvocationId: "inv", RequestId: "register"}, EffectId: "effect", Source: useCase, ExpectedDesignVersion: "old", Validation: bc.UC01DraftValidationIdentity{AttemptId: "a", Sequence: 2}}
		r := exchange(t, ctx, requests, results, bc.ModelEvidenceCall{Operation: bc.ModelEvidenceOperationValidate, Scope: base.Scope, ModelEntry: entry, Exchange: &x, RegisteredDraftValidation: &bc.UC01RegisteredDraftValidation{Exchange: x, Registration: reg, RegisteredDesignVersion: "new"}})
		if r.Blocker != nil {
			t.Log(*r.Blocker)
		}
		if r.Diagnostics != nil {
			t.Log(r.Diagnostics.Entries)
		}
		return r.Blocker == nil && r.RegisteredDraftValidation != nil && r.RegisteredDraftValidation.Observed.Disposition == bc.UC01ValidationStatePassed
	}
	if check(worker) {
		t.Fatal("reference resolved without Needs")
	}
	scoped, closeScope, err := worker.WithApprovedSources(t.Context(), []bc.UC01WorkingDraftSource{needs})
	if err != nil {
		t.Fatal(err)
	}
	defer closeScope()
	if scoped.SnapshotRoot == root || !check(scoped) {
		t.Fatal("approved Needs absent during Use cases registration")
	}
	x := bc.EvidenceExchange{InvocationId: "inv", RequestId: "inspect"}
	read := bc.UC01DraftReadSet{Base: base, CurrentStage: "Use cases", Request: bc.UC01DraftPreparationRead{Exchange: bc.EvidenceExchange{InvocationId: "inv", RequestId: "read"}, StageName: "Use cases"}, Schedule: &bc.UC01DraftStageSchedule{EffectiveOrder: []string{"Needs", "Use cases", "Final validation"}, FinalStage: "Final validation", PendingStages: []string{"Use cases"}}, ApprovedInputs: useCase.ObservedInputs}
	observed := false
	inspect := scoped.InspectDraftEdit(t.Context(), bc.ModelEvidenceCall{Operation: bc.ModelEvidenceOperationInspectDraftEdit, Scope: base.Scope, ModelEntry: entry, Exchange: &x, Draft: []bc.SourceFile{useCase.Overlay[0]}, DraftReadSet: &read}, func(_ context.Context, c bc.UC01DraftCandidate, elements []ma.DraftElement) (ma.DraftInventory, error) {
		inv := ma.DraftInventory{Candidate: c, Elements: map[string]ma.DraftElementInventory{}, ReadInputs: useCase.ObservedInputs}
		for _, e := range elements {
			if e.QualifiedName == "Needs::Operator" && c.Fingerprint == useCase.Revision.Fingerprint {
				observed = true
			}
			inv.Elements[e.ID] = ma.DraftElementInventory{Fingerprint: e.Fingerprint, ModelElements: []string{e.ID}, ModelingPatterns: []string{e.Kind}, Slices: []api.UC01ArtifactSlice{{SliceId: "use", ModelPart: api.UC01ModelPartNeedsAndUseCases}}}
		}
		return inv, nil
	})
	if !observed || inspect.AffectedDraft == nil {
		t.Fatal("approved Needs absent during inspection")
	}
	if _, err := os.Stat(filepath.Join(root, "model/needs.sysml")); !os.IsNotExist(err) {
		t.Fatal("immutable base changed")
	}
	closeScope()
	if _, err := os.Stat(scoped.SnapshotRoot); !os.IsNotExist(err) {
		t.Fatal("draft workspace was retained")
	}
	deny := func(sources ...bc.UC01WorkingDraftSource) {
		t.Helper()
		bad, cleanup, err := worker.WithApprovedSources(t.Context(), sources)
		if cleanup != nil {
			cleanup()
		}
		if err == nil || bad.SnapshotRoot != "" {
			t.Fatal("accepted incomplete or conflicting source")
		}
	}
	deny(needs, source("Other", "model/needs.sysml", "package Altered;"))
	deny(useCase)
	wrong := needs
	wrong.Base.Scope.SnapshotId = "stale"
	deny(wrong)
	stale := useCase
	stale.ObservedInputs = []api.UC01RevisionBinding{{StageName: "Needs", RevisionKey: "rev-Needs", Fingerprint: "stale"}}
	deny(needs, stale)
	needs.Overlay[0].Contents += " "
	deny(needs)
}
