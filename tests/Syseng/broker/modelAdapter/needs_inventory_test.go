package modeladapter_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	ma "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func needsDigest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func needsClass(id, qualifiedName, kind, record, slice string) ma.NeedsClassification {
	element := ma.DraftElement{ID: id, QualifiedName: qualifiedName, Kind: kind, Fingerprint: needsDigest(record)}
	return ma.NeedsClassification{Element: element, Labels: ma.DraftElementInventory{
		Fingerprint:      element.Fingerprint,
		ModelElements:    []string{"Needs::" + record},
		ModelingPatterns: []string{"SysML::" + kind},
		Slices:           []api.UC01ArtifactSlice{{SliceId: slice, ModelPart: api.UC01ModelPartNeedsAndUseCases}},
	}}
}

func TestNeedsInventoryProviderFreezesClosedWorldBeforeAndAfter(t *testing.T) {
	base := bc.BoundModelSelection{Scope: bc.EvidenceScope{ProjectId: "project", SnapshotId: "snapshot"}, ModelEntry: "model/system_model.sysml"}
	candidate := bc.UC01DraftCandidate{StageName: "Needs", Base: base, Fingerprint: needsDigest("proposal")}
	transition := needsDigest("needs transition")
	unnamed := needsClass("@base-unnamed", "", "PartUsage", "unnamed boundary", "base-boundary")
	removed := needsClass("@base-removed", "Needs::Retired", "RequirementUsage", "retired need", "retired-need")
	retained := needsClass("@proposal-retained", "Needs::Operator", "PartUsage", "operator need", "operator-need")
	added := needsClass("@proposal-added", "Needs::Response", "RequirementUsage", "response need", "response-need")
	wantBefore := []ma.NeedsClassification{needsClass("@base-unnamed", "", "PartUsage", "unnamed boundary", "base-boundary"), needsClass("@base-removed", "Needs::Retired", "RequirementUsage", "retired need", "retired-need")}
	wantAfter := []ma.NeedsClassification{needsClass("@proposal-retained", "Needs::Operator", "PartUsage", "operator need", "operator-need"), needsClass("@proposal-added", "Needs::Response", "RequirementUsage", "response need", "response-need")}
	inventory := ma.NeedsInventory{Candidate: candidate, TransitionDigest: transition, Before: []ma.NeedsClassification{unnamed, removed}, After: []ma.NeedsClassification{retained, added}}
	provider, err := inventory.Provider(base, transition)
	if err != nil {
		t.Fatal(err)
	}

	// Provider data remains the reviewed snapshot after its source is mutated.
	inventory.Before[0].Element.Kind = "changed"
	inventory.Before[0].Labels.ModelElements[0] = "changed"
	inventory.Before[0].Labels.Slices[0].SliceId = "changed"
	inventory.After[0].Element.QualifiedName = "changed"
	inventory.After[0].Labels.ModelingPatterns[0] = "changed"
	inventory.Candidate.Fingerprint = "changed"
	inventory.TransitionDigest = "changed"

	check := func(candidate bc.UC01DraftCandidate, expected []ma.NeedsClassification) {
		t.Helper()
		elements := make([]ma.DraftElement, 0, len(expected))
		for _, item := range expected {
			elements = append(elements, item.Element)
		}
		// Input order does not alter the closed-world record set.
		slices.Reverse(elements)
		got, err := provider(t.Context(), candidate, elements)
		if err != nil {
			t.Fatal(err)
		}
		if got.Candidate != candidate || got.ReadInputs == nil || len(got.ReadInputs) != 0 || len(got.Elements) != len(expected) {
			t.Fatalf("unexpected inventory header: %+v", got)
		}
		for _, want := range expected {
			entry, ok := got.Elements[want.Element.ID]
			if !ok || entry.Fingerprint != want.Element.Fingerprint || !slices.Equal(entry.ModelElements, want.Labels.ModelElements) || !slices.Equal(entry.ModelingPatterns, want.Labels.ModelingPatterns) || !slices.Equal(entry.Slices, want.Labels.Slices) {
				t.Fatalf("element %q was not preserved exactly: %+v", want.Element.ID, entry)
			}
		}
	}
	before := candidate
	before.Fingerprint = ""
	check(before, wantBefore)
	check(candidate, wantAfter)
}

func TestNeedsInventoryProviderRejectsMismatchedAndIncompleteEvidence(t *testing.T) {
	base := bc.BoundModelSelection{Scope: bc.EvidenceScope{ProjectId: "project", SnapshotId: "snapshot"}, ModelEntry: "model/system_model.sysml"}
	candidate := bc.UC01DraftCandidate{StageName: "Needs", Base: base, Fingerprint: needsDigest("proposal")}
	transition := needsDigest("needs transition")
	first := needsClass("@first", "Needs::First", "PartUsage", "first need", "first")
	second := needsClass("@second", "Needs::Second", "PartUsage", "second need", "second")
	newInventory := func() ma.NeedsInventory {
		return ma.NeedsInventory{Candidate: candidate, TransitionDigest: transition, Before: []ma.NeedsClassification{first}, After: []ma.NeedsClassification{second}}
	}
	denied := func(t *testing.T, inventory ma.NeedsInventory, pin string, bound bc.BoundModelSelection, request bc.UC01DraftCandidate, elements []ma.DraftElement, cancel bool) {
		t.Helper()
		provider, err := inventory.Provider(bound, pin)
		if err != nil {
			return
		}
		ctx := t.Context()
		if cancel {
			var stop context.CancelFunc
			ctx, stop = context.WithCancel(ctx)
			stop()
		}
		if _, err := provider(ctx, request, elements); err == nil {
			t.Fatal("accepted mismatched or incomplete Needs evidence")
		}
	}

	t.Run("transition pin", func(t *testing.T) {
		denied(t, newInventory(), needsDigest("other"), base, candidate, []ma.DraftElement{second.Element}, false)
	})
	t.Run("base", func(t *testing.T) {
		wrong := base
		wrong.Scope.SnapshotId = "other"
		denied(t, newInventory(), transition, wrong, candidate, []ma.DraftElement{second.Element}, false)
	})
	t.Run("candidate", func(t *testing.T) {
		wrong := candidate
		wrong.Fingerprint = needsDigest("other proposal")
		denied(t, newInventory(), transition, base, wrong, []ma.DraftElement{second.Element}, false)
	})
	t.Run("missing", func(t *testing.T) { denied(t, newInventory(), transition, base, candidate, nil, false) })
	t.Run("extra", func(t *testing.T) {
		denied(t, newInventory(), transition, base, candidate, []ma.DraftElement{second.Element, first.Element}, false)
	})
	t.Run("duplicate ID", func(t *testing.T) {
		duplicate := second.Element
		duplicate.Kind = "other"
		denied(t, newInventory(), transition, base, candidate, []ma.DraftElement{second.Element, duplicate}, false)
	})
	t.Run("ambiguous qualified name", func(t *testing.T) {
		ambiguous := second
		ambiguous.Element.ID = "@third"
		denied(t, ma.NeedsInventory{Candidate: candidate, TransitionDigest: transition, Before: []ma.NeedsClassification{first}, After: []ma.NeedsClassification{second, ambiguous}}, transition, base, candidate, []ma.DraftElement{second.Element, ambiguous.Element}, false)
	})
	t.Run("canceled", func(t *testing.T) {
		denied(t, newInventory(), transition, base, candidate, []ma.DraftElement{second.Element}, true)
	})
}
