//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func n1FirstCommit(t *testing.T, s *N1Stores, g *n1Creation) (api.AgentAttempt, *bc.UC01FirstNeedsSettlement) {
	t.Helper()
	ctx := t.Context()
	if err := s.create(ctx, g); err != nil {
		t.Fatal(err)
	}
	o, err := s.open(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	defer o.Close()
	fp := "interview"
	a := api.AgentAttempt{Caller: s.spec.Caller, Operation: "syseng_design", AttemptId: "one", RequestFingerprint: &fp}
	c := firstTestCreation(s.spec.State, a)
	key := c.Admission.Key
	b, err := json.Marshal(key)
	if err != nil {
		t.Fatal(err)
	}
	reserve := first.BeforeEntry(func() error {
		tx, err := o.control.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err = tx.ExecContext(ctx, "UPDATE activation SET spent=?,receipt=?", key.EffectId, first.Digest(b)); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE reservation.first_needs SET retained=?", b); err != nil {
			return err
		}
		return tx.Commit()
	})
	original, err := o.policy.CreateFirstNeeds(ctx, a, s.spec.State, c, designCheck(), reserve)
	if err != nil {
		t.Fatal(err)
	}
	return a, original
}

func TestN1RecoverCommittedDesign(t *testing.T) {
	for _, mode := range []string{"exact", "settlement", "ledger", "schedule", "receipt", "lost-journal"} {
		t.Run(mode, func(t *testing.T) {
			ctx := t.Context()
			s, g := testStoreSession(t)
			a, r := n1FirstCommit(t, s, g)
			p := a.Caller.ProjectId
			db, err := openProtectedFile(ctx, s.spec.Records)
			if err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "settlement":
				wrong := "substitution"
				r.CommittedDesignVersion = &wrong
				err = saveRecord(ctx, db, p, "", "", "uc01-first-settlement", r.Key.EffectId, *r)
			case "ledger":
				err = saveRecord(ctx, db, p, "", "", designRecord, "current", bc.UC01ReviewLedger{LastValidationSequence: 10})
			case "schedule":
				err = saveRecord(ctx, db, p, "", "", "uc01-draft-stage-schedule", "current", firstSchedule{Version: *r.CommittedDesignVersion})
			case "receipt", "lost-journal":
				var controlErr error
				control, journal, controlErr := openFirstFiles(ctx, s.spec)
				if controlErr != nil {
					t.Fatal(controlErr)
				}
				if mode == "receipt" {
					_, err = control.ExecContext(ctx, "UPDATE activation SET receipt='different'")
				} else {
					_, err = journal.ExecContext(ctx, "UPDATE first_needs SET retained=NULL")
				}
				control.Close()
				journal.Close()
			}
			db.Close()
			if err != nil {
				t.Fatal(err)
			}
			again, err := s.open(ctx, true)
			if err != nil {
				if mode == "exact" {
					t.Fatal(err)
				}
				return
			}
			defer again.Close()
			if mode != "exact" {
				t.Fatal("renewal allowed altered state")
			}
			query := bc.UC01FirstNeedsRead{Key: r.Key, Exchange: bc.EvidenceExchange{InvocationId: "resume", RequestId: "readback"}}
			read, err := again.policy.ReadFirstNeeds(ctx, a, s.spec.State, query, designCheck())
			if err != nil || read == nil || !reflect.DeepEqual(read.Original, r) || read.Current == nil || read.Current.DesignVersion != *r.CommittedDesignVersion {
				t.Fatal("lost original design", err)
			}
		})
	}
}

func n1SavedDraft(t *testing.T) (*N1Stores, api.AgentAttempt, *bc.UC01WorkingDraftSource, string, []byte) {
	t.Helper()
	ctx := t.Context()
	s, g := testStoreSession(t)
	a, r := n1FirstCommit(t, s, g)
	prior, err := os.ReadFile(s.spec.Records)
	if err != nil {
		t.Fatal(err)
	}
	o, err := s.open(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	w := DraftWriter{Store: o.policy, Anchor: s.candidate.Anchor, Path: pilotRecords}
	observation := pilotN1Draft(pilotFiles(t), *r.CommittedDesignVersion)
	prepared, err := w.Prepare(ctx, a, observation, designCheck())
	if err != nil {
		t.Fatal(err)
	}
	if err = w.Commit(ctx, a, prepared, designCheck()); err != nil {
		t.Fatal(err)
	}
	source, err := w.Reconcile(ctx, a, observation.Draft.DraftId, designCheck())
	if err != nil || source == nil {
		t.Fatal("no reconciled draft", err)
	}
	version, err := w.RegistrationVersion(ctx, a, *source, designCheck())
	if err != nil || version == *r.CommittedDesignVersion {
		t.Fatal("draft did not advance", err)
	}
	if err = o.Close(); err != nil {
		t.Fatal(err)
	}
	return s, a, source, version, prior
}

func TestN1RecoverSavedDraft(t *testing.T) {
	ctx := t.Context()
	s, a, source, version, prior := n1SavedDraft(t)
	resumed, err := s.open(ctx, true)
	if err != nil {
		t.Fatal("valid draft", err)
	}
	w := DraftWriter{Store: resumed.policy, Anchor: s.candidate.Anchor, Path: pilotRecords}
	got, err := w.RegistrationVersion(ctx, a, *source, designCheck())
	if err != nil || got != version {
		t.Fatal("lost staged version", err)
	}
	source.Overlay[0].Contents += "changed"
	if err = saveRecord(ctx, resumed.policy.db, a.Caller.ProjectId, "", "", draftSource, "Needs", *source); err != nil {
		t.Fatal(err)
	}
	if err = resumed.Close(); err != nil {
		t.Fatal(err)
	}
	if bad, err := s.open(ctx, true); err == nil {
		bad.Close()
		t.Fatal("accepted altered Needs source")
	}

	if err = os.WriteFile(s.spec.Records, prior, 0600); err != nil {
		t.Fatal(err)
	}
	if stale, err := s.open(ctx, true); err == nil {
		stale.Close()
		t.Fatal("restored older valid Records image hid committed draft")
	}
}
