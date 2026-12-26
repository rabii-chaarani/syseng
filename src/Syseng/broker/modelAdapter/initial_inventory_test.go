package modeladapter

import (
	"strings"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestInitialNoteIsDisjointAndComplete(t *testing.T) {
	base := bc.BoundModelSelection{Scope: bc.EvidenceScope{ProjectId: "p", SnapshotId: "s"}, ModelEntry: "model/main.sysml"}
	pin := strings.Repeat("a", 64)
	note := func(hex string) NeedsClassification {
		e := DraftElement{ID: "doc", Kind: "sysx:Note", Fingerprint: strings.Repeat(hex, 64)}
		return NeedsClassification{Element: e, Labels: DraftElementInventory{Fingerprint: e.Fingerprint, ModelElements: []string{"doc"}, ModelingPatterns: []string{"sysx:Note"}, Slices: []api.UC01ArtifactSlice{{SliceId: "N1", ModelPart: api.UC01ModelPartNeedsAndUseCases}}}}
	}
	ambient := DraftElement{ID: "requirement", Kind: "RequirementDefinition", Fingerprint: pin, QualifiedName: "App::Requirement"}
	m := NeedsInventory{Candidate: bc.UC01DraftCandidate{Base: base, StageName: "Needs", Fingerprint: pin}, TransitionDigest: pin, Before: []NeedsClassification{note("b")}, After: []NeedsClassification{note("c")}, Unchanged: []DraftElement{ambient}}
	if _, err := m.Provider(base, pin); err == nil {
		t.Fatal("partial inventory on generic path")
	}
	if _, err := m.BindInitial(base, pin); err != nil {
		t.Fatal(err)
	}
	if _, err := m.BindInitial(base, strings.Repeat("e", 64)); err == nil {
		t.Fatal("wrong transition")
	}
	checkUnchangedRecords(t, m, ambient)
	m.Unchanged = []DraftElement{m.Before[0].Element}
	if _, err := m.BindInitial(base, pin); err == nil {
		t.Fatal("overlapping inventories")
	}
	m.Unchanged = []DraftElement{ambient, ambient}
	if _, err := m.BindInitial(base, pin); err == nil {
		t.Fatal("duplicate unchanged identity")
	}
}

func TestInitialNoteRequiresOriginalRead(t *testing.T) {
	b := bc.BoundModelSelection{Scope: bc.EvidenceScope{ProjectId: "project", SnapshotId: "base"}, ModelEntry: "model/main.sysml"}
	l := &bc.UC01FirstNeedsSourceLineage{OriginalEffectId: "create", ReservationId: "reservation", DesignVersion: "initial", Base: b}
	read := bc.UC01DraftReadSet{CurrentStage: "Needs", Base: b, FirstNeedsLineage: l}
	q := bc.ModelEvidenceCall{DraftReadSet: &read}
	if !initialRead(q) {
		t.Fatal("current head refused")
	}
	read.Predecessor = &api.UC01RevisionBinding{}
	if initialRead(q) {
		t.Fatal("working predecessor")
	}
	read.Predecessor = nil
	read.CurrentStage = "Use cases"
	if initialRead(q) {
		t.Fatal("later stage")
	}
	read.CurrentStage = "Needs"
	l.Base.Scope.SnapshotId = "stale"
	if initialRead(q) {
		t.Fatal("stale lineage")
	}
}

func checkUnchangedRecords(t *testing.T, m NeedsInventory, ambient DraftElement) {
	t.Helper()
	pins, err := m.freezeContext()
	if err != nil {
		t.Fatal(err)
	}
	m.Unchanged[0].Fingerprint = strings.Repeat("f", 64)
	for _, e := range []DraftElement{m.Before[0].Element, m.After[0].Element} {
		got, err := pins.projected([]DraftElement{ambient, e})
		if err != nil || len(got) != 1 || got[0] != e {
			t.Fatal("lost reviewed record")
		}
		for _, bad := range [][]DraftElement{{e}, {e, e}, {ambient, ambient}, {m.Unchanged[0], e}, {ambient, e, e}} {
			if _, err := pins.projected(bad); err == nil {
				t.Fatal("incomplete or changed ambient records")
			}
		}
	}

}
