//go:build syseng_codebasegraph

package projectRecords

import (
	"bytes"

	"encoding/json"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"os"
	"path/filepath"
	"testing"
)

func TestN1RegisteredInventoryAndCommit(t *testing.T) {
	dir := os.Getenv("SYSENG_TEST_N1_DIR")
	if dir == "" {
		t.Skip("requires private codebaseGraph proposal and reviewed inventory")
	}

	w, c, b := signedPilotFixture(t)
	inv, err := os.ReadFile(filepath.Join(dir, "expected.json"))
	if err != nil || c.VerifyPackage(w.Anchor, b, inv) != nil {
		t.Fatal("registered inventory rejected", err)
	}
	checkStaleConsent(t, w, c, b, inv)
	a, o := pilotObservation(t, w, pilotFiles(t))
	checkN1Transaction(t, w, a, o)
}

func pilotFiles(t *testing.T) []bc.SourceFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(os.Getenv("SYSENG_TEST_N1_DIR"), "proposal.json"))
	if err != nil {
		t.Fatal(err)
	}
	var call api.DesignCall
	if err := json.Unmarshal(raw, &call); err != nil || call.Draft == nil {
		t.Fatal("missing draft", err)
	}
	return []bc.SourceFile(call.Draft.Files)
}

func checkStaleConsent(t *testing.T, w DraftWriter, c CodebaseGraphConsent, b, inv []byte) {
	t.Helper()
	stale := c
	stale.Challenge[0] ^= 1
	if stale.VerifyPackage(w.Anchor, b, inv) == nil {
		t.Fatal("wrong enrollment challenge")
	}
	stale = c
	stale.EngineerKey = w.Anchor.Root
	if stale.VerifyPackage(w.Anchor, b, inv) == nil {
		t.Fatal("wrong verification key")
	}
	inv[0] ^= 1
	if c.VerifyPackage(w.Anchor, b, inv) == nil {
		t.Fatal("changed inventory")
	}
}

func pilotLedger(t *testing.T, w DraftWriter) []byte {
	t.Helper()
	var data []byte
	if err := w.Store.db.QueryRow("SELECT payload FROM project_records WHERE project_id=? AND record_type='design'", w.Anchor.Project).Scan(&data); err != nil {
		t.Fatal(err)
	}
	return data
}

func checkN1Transaction(t *testing.T, w DraftWriter, a api.AgentAttempt, o DraftObservation) {
	t.Helper()
	ctx := t.Context()
	before := pilotLedger(t, w)
	other := o
	other.Work.ModelElements = []string{selectedNote, "another"}
	if _, err := w.Prepare(ctx, a, other, designCheck()); err == nil {
		t.Fatal("prepared extra element")
	}
	p, err := w.Prepare(ctx, a, o, designCheck())
	if err != nil {
		t.Fatal(err)
	}
	p.Observation.Work.ModelElements = other.Work.ModelElements
	if w.Commit(ctx, a, p, designCheck()) == nil || !bytes.Equal(before, pilotLedger(t, w)) {
		t.Fatal("commit admitted extra scope or mutated ledger")
	}
	p, err = w.Prepare(ctx, a, o, designCheck())
	if err != nil {
		t.Fatal(err)
	}
	if err = w.Commit(ctx, a, p, designCheck()); err != nil || bytes.Equal(before, pilotLedger(t, w)) {
		t.Fatal("exact candidate did not commit in isolated fixture", err)
	}
}

func pilotObservation(t *testing.T, w DraftWriter, files []bc.SourceFile) (api.AgentAttempt, DraftObservation) {
	t.Helper()
	ctx := t.Context()
	s := w.Store
	a := designAttemptForProject(t, s, w.Anchor.Project)
	work := pilotTestWork()
	state, create := provisionFirstOnBase(t, s, a, work.Candidate.Base)
	receipt, err := s.CreateFirstNeeds(ctx, a, state, create, designCheck(), first.BeforeEntry(func() error { return nil }))
	if err != nil {
		t.Fatal(err)
	}
	return a, pilotN1Draft(files, *receipt.CommittedDesignVersion)
}

func pilotN1Draft(files []bc.SourceFile, version string) DraftObservation {
	work := pilotTestWork()
	rev := api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "n1", Fingerprint: expectedOverlay}
	source := bc.UC01WorkingDraftSource{Base: work.Candidate.Base, Revision: rev, Overlay: files}
	return DraftObservation{Work: work, Draft: api.UC01Draft{DraftId: "n1", Revision: rev, Slices: work.CandidateSlices, InputsObserved: true}, Commit: bc.UC01WorkingDraftSourceCommit{ExpectedDesignVersion: version, Source: source}}
}
