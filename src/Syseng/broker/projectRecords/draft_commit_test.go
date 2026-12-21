package projectRecords

import (
	"bytes"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"testing"
)

func draftFixture(t *testing.T) (*PolicyStore, api.AgentAttempt, DraftWriter, DraftObservation) {
	t.Helper()
	s, path, anchor := installedRules(t, []installedDraftRule{{"yes", "allow", "element", "Pump", ""}, {"cases", "allow", "element", "PumpUseCases", ""}, {"package", "allow", "pattern", "Package", ""}, {"no", "prohibit", "pattern", "danger", ""}})
	a := designAttempt(t, s)
	state, c := provisionFirst(t, s, a)
	receipt, err := s.CreateFirstNeeds(t.Context(), a, state, c, designCheck(), first.BeforeEntry(func() error { return nil }))
	if err != nil {
		t.Fatal(err)
	}
	work := draftWork()
	work.CandidateSlices = []api.UC01ArtifactSlice{{SliceId: "pump", ModelPart: api.UC01ModelPartNeedsAndUseCases}}
	work.TouchedSlices = []string{"pump"}
	rev := api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "r1", Fingerprint: work.Candidate.Fingerprint}
	src := bc.UC01WorkingDraftSource{Base: work.Candidate.Base, Revision: rev, Overlay: []bc.SourceFile{{Path: "model/main.sysml", Contents: "package Pump {}"}}}
	rev.Fingerprint = draftDigest(draftJSON(t, src.Overlay))
	work.Candidate.Fingerprint = rev.Fingerprint
	src.Revision = rev
	obs := DraftObservation{Work: work, Draft: api.UC01Draft{DraftId: "one", Revision: rev, Slices: work.CandidateSlices, InputsObserved: true}, Commit: bc.UC01WorkingDraftSourceCommit{ExpectedDesignVersion: *receipt.CommittedDesignVersion, Source: src}}
	return s, a, DraftWriter{Store: s, Path: path, Anchor: anchor}, obs
}

func TestDraftEntry(t *testing.T) {
	ctx := t.Context()
	for _, which := range []string{"denied", "revoked", "changed rules", "stale predecessor", "committed"} {
		t.Run(which, func(t *testing.T) {
			s, a, w, obs := draftFixture(t)
			before, _ := draftRuleState(ctx, s.db, "proj")
			ledger := func() []byte {
				var b []byte
				if err := s.db.QueryRow("SELECT payload FROM project_records WHERE record_type='design'").Scan(&b); err != nil {
					t.Fatal(err)
				}
				return b
			}
			original := ledger()
			if which == "denied" {
				obs.Work.ModelingPatterns = []string{"danger"}
			}
			prepared, err := w.Prepare(ctx, a, obs, designCheck())
			if which == "denied" {
				if err == nil || !bytes.Equal(original, ledger()) {
					t.Fatal("prohibition ignored")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			obs.Commit.Source.Overlay[0].Contents = "changed"
			switch which {
			case "revoked":
				err = s.RevokeCurrentPolicy(ctx, a.Caller, a.Operation)
			case "changed rules":
				_, err = s.db.Exec("UPDATE project_records SET payload=? WHERE record_type=?", before[:10], draftRuleAuthority)
			case "stale predecessor":
				err = saveRecord(ctx, s.db, "proj", "", "", "design-version", "current", "changed")
			}
			if err != nil {
				t.Fatal(err)
			}
			err = w.Commit(ctx, a, prepared, designCheck())
			if which != "committed" {
				if err == nil || !bytes.Equal(original, ledger()) {
					t.Fatal("unauthorized write")
				}
				return
			}
			if err != nil || bytes.Equal(original, ledger()) {
				t.Fatalf("missing edit: %v", err)
			}
			if _, err = w.Prepare(ctx, a, obs, designCheck()); err == nil {
				t.Fatal("new proposal before readback")
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			w.Store, err = OpenPolicyStore(ctx, w.Path)
			if err != nil {
				t.Fatal(err)
			}
			defer w.Store.Close()
			a = designAttempt(t, w.Store)
			other := a
			other.AttemptId = "other"
			if _, err = w.Reconcile(ctx, other, "one", designCheck()); err == nil {
				t.Fatal("foreign attempt")
			}
			got, err := w.Reconcile(ctx, a, "one", designCheck())
			if err != nil || got == nil || got.Overlay[0].Contents != "package Pump {}" {
				t.Fatalf("wrong readback: %+v %v", got, err)
			}
			if err = w.Commit(ctx, a, prepared, designCheck()); err == nil {
				t.Fatal("replayed write")
			}
		})
	}
}

func TestDraftOverlaySubstitution(t *testing.T) {
	_, a, w, o := draftFixture(t)
	o.Commit.Source.Overlay[0].Contents = "package Other {}"
	if _, err := w.Prepare(t.Context(), a, o, designCheck()); err == nil {
		t.Fatal("accepted overlay under another fingerprint")
	}
}
