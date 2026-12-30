//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestN1ReviewRestore(t *testing.T) {
	for _, choice := range []string{"approve", "withhold"} {
		t.Run(choice, func(t *testing.T) { n1ReviewRestore(t, choice) })
	}
}

func n1ReviewRestore(t *testing.T, choice string) {
	s, a, src, version, _ := n1SavedDraft(t)
	ctx := t.Context()
	o, err := s.open(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	w := DraftWriter{Store: o.policy, Anchor: s.candidate.Anchor, Path: pilotRecords}
	reg := bc.UC01DraftValidationRegistration{Exchange: bc.EvidenceExchange{InvocationId: "test", RequestId: "register"}, EffectId: "validation", ExpectedDesignVersion: version, Source: *src, Validation: bc.UC01DraftValidationIdentity{AttemptId: "check", Sequence: 1}}
	if err = w.Register(ctx, a, reg, designCheck()); err != nil {
		t.Fatal(err)
	}
	v := bc.UC01ValidationAttempt{AttemptId: "check", Sequence: 1, Checked: src.Revision, ChecksRun: []bc.UC01CheckKind{bc.UC01CheckKindModelRules}, Disposition: bc.UC01ValidationStatePassed, Completed: &bc.DraftValidationEvent{DraftFingerprint: src.Revision.Fingerprint, Sequence: 1, ChecksPassed: true}}
	handle := dc.NewCheckedReviewHandler(dc.RegisteredReviewTransaction(reg, v, w.Review))
	caller := api.AuthenticatedCaller{Role: api.CallerRoleEngineer, ProjectId: pilotProject, PrincipalId: pilotEngineer}
	offer, err := handle(ctx, caller, api.ReadReviewOffer{StageName: "Needs"})
	if err != nil || offer.Offer == nil {
		t.Fatal("fixture offer missing", err)
	}
	if _, _, err = o.verifiedDecision(ctx, dc.ValidateN1Decision); err == nil {
		t.Fatal("unconsumed offer counted as settled")
	}
	saved, err := os.ReadFile(s.spec.Records)
	if err != nil {
		t.Fatal(err)
	}
	beforeSeal, err := os.ReadFile(n1HeadPath(s.spec))
	if err != nil {
		t.Fatal(err)
	}
	lease, err := o.control.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	result, err := handle(ctx, caller, api.DecideReviewOffer{OfferId: offer.Offer.OfferId, DraftId: offer.Offer.Draft.DraftId, Choice: owner.UC01Decision(choice)})
	if endErr := lease.Rollback(); endErr != nil {
		t.Fatal(endErr)
	}
	if err != nil || (choice == "approve" && result.Outcome != api.UC01OutcomeAccepted) || (choice == "withhold" && (result.Outcome != api.UC01OutcomeQuestion || result.Reason != "approval was withheld")) {
		t.Fatalf("fixture decision %v %v", result, err)
	}
	reviewed, err := w.RegistrationVersion(ctx, a, *src, designCheck())
	if err != nil {
		t.Fatal(err)
	}
	if err = o.Close(); err != nil {
		t.Fatal(err)
	}
	current, err := s.open(ctx, true)
	if err != nil {
		t.Fatal("current review refused", err)
	}
	selected, withheld, err := current.verifiedDecision(ctx, dc.ValidateN1Decision)
	if err != nil || selected != reviewed || withheld != (choice == "withhold") {
		t.Fatalf("unverified preserved decision %q %t %v", selected, withheld, err)
	}
	if _, _, err = current.verifiedDecision(ctx, func(raw []byte, caller api.AuthenticatedCaller, r bc.UC01DraftValidationRegistrationReceipt) (bool, bool) {
		caller.PrincipalId = "other"
		return dc.ValidateN1Decision(raw, caller, r)
	}); err == nil {
		t.Fatal("accepted foreign review principal")
	}
	w.Store = current.policy
	got, err := w.RegistrationVersion(ctx, a, *src, designCheck())
	if err != nil || reviewed != got {
		t.Fatal("reviewed version changed", err)
	}
	if err = current.Close(); err != nil {
		t.Fatal(err)
	}
	head := n1HeadPath(s.spec)
	afterSeal, err := os.ReadFile(head)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(head, beforeSeal, 0600); err != nil {
		t.Fatal(err)
	}
	if stale, e := s.open(ctx, true); e == nil {
		stale.Close()
		t.Fatal("old metadata accepted")
	}
	if err = os.WriteFile(head, afterSeal, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(s.spec.Records, saved, 0600); err != nil {
		t.Fatal(err)
	}
	if stale, e := s.open(ctx, true); e == nil {
		stale.Close()
		t.Fatal("predecision database accepted")
	}
}

func TestN1ProtectedMetadata(t *testing.T) {
	for _, mode := range []string{"dropped", "changed-mode", "replaced", "rollback", "missing", "journal", "super-journal", "wal", "shm"} {
		t.Run(mode, func(t *testing.T) {
			s, g := testStoreSession(t)
			ctx := t.Context()
			a, _ := n1FirstCommit(t, s, g)
			path := n1HeadPath(s.spec)
			switch mode {
			case "missing", "journal", "super-journal", "wal", "shm":
				var err error
				if mode == "missing" {
					err = os.Remove(path)
				} else {
					suffix := map[string]string{"journal": "-journal", "super-journal": "-mjABC", "wal": "-wal", "shm": "-shm"}[mode]
					err = os.WriteFile(path+suffix, []byte("interrupted"), 0600)
				}
				if err != nil {
					t.Fatal(err)
				}
				if db, e := s.open(ctx, true); e == nil {
					db.Close()
					t.Fatal("opened incomplete file set")
				}
				return
			}
			o, err := s.open(ctx, true)
			if err != nil {
				t.Fatal(err)
			}
			defer o.Close()
			db := o.policy.db
			switch mode {
			case "dropped":
				db.SetMaxIdleConns(0)
			case "changed-mode":
				_, err = db.Exec("PRAGMA n1_head.synchronous=NORMAL")
			case "replaced":
				var contents []byte
				contents, err = os.ReadFile(path)
				if err == nil {
					err = os.Rename(path, path+".old")
				}
				if err == nil {
					err = os.WriteFile(path, contents, 0600)
				}
			case "rollback":
				stop := errors.New("abort before commit")
				_, e := o.policy.firstFenceDraft(ctx, a, designCheck(), func(w *draftWriteTracker) error {
					_, e := w.ExecContext(ctx, "UPDATE project_records SET payload='different' WHERE record_type='design-version'")
					return e
				}, func(*draftWriteTracker) error { return stop })
				if !errors.Is(e, stop) {
					t.Fatal(e)
				}
				if e = s.checkRetained(ctx, o, true); e != nil {
					t.Fatal("rollback lost original head", e)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			reached := false
			if _, e := o.policy.WithCurrentPolicy(ctx, a, func(context.Context, bc.StoredAttemptPolicy) error { reached = true; return nil }); e == nil || reached {
				t.Fatal("published without trusted metadata")
			}
			if e := o.policy.firstFence(ctx, a, designCheck(), func(*sql.Tx) error { reached = true; return nil }); e == nil || reached {
				t.Fatal("writer entered without trusted metadata")
			}
		})
	}
}
