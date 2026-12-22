package projectRecords

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestScenarioReview(t *testing.T) {
	for _, which := range []string{"accept", "withhold", "decline", "changed terms", "wrong reviewer", "stale preflight", "absent"} {
		t.Run(which, func(t *testing.T) {
			ctx := t.Context()
			store, a, w, o := draftFixture(t)
			src, err := w.Edit(o)(ctx, a, designCheck)
			if err != nil {
				t.Fatal(err)
			}
			version, err := w.RegistrationVersion(ctx, a, *src, designCheck())
			if err != nil {
				t.Fatal(err)
			}
			reg := bc.UC01DraftValidationRegistration{Exchange: bc.EvidenceExchange{InvocationId: "inv", RequestId: "reg"}, EffectId: "eff", ExpectedDesignVersion: version, Source: *src, Validation: bc.UC01DraftValidationIdentity{AttemptId: "check", Sequence: 1}}
			if err := w.Register(ctx, a, reg, designCheck()); err != nil {
				t.Fatal(err)
			}
			validation := bc.UC01ValidationAttempt{AttemptId: "check", Sequence: 1, Checked: src.Revision, Disposition: bc.UC01ValidationStatePassed, ChecksRun: []bc.UC01CheckKind{bc.UC01CheckKindModelRules}, Completed: &bc.DraftValidationEvent{Sequence: 1, ChecksPassed: true, DraftFingerprint: src.Revision.Fingerprint}}
			tx := dc.RegisteredReviewTransaction(reg, validation, w.Review)
			caller := api.AuthenticatedCaller{PrincipalId: "engineer", Role: api.CallerRoleEngineer, ProjectId: "proj"}
			offer := api.UC01ApprovalOffer{OfferId: "check", Draft: o.Draft}
			terms := bc.UC01EarlyScenarioTerms{Base: src.Base, OverlaySnapshotId: "overlay", ClosureFingerprint: "closure", Request: api.SimulationRequest{ScenarioName: "Pump::Start"}, BoundInputs: "speed=2", ExpectedBehaviour: "running"}
			checked := bc.UC01CheckedScenarioOffer{Scope: bc.UC01ScenarioReviewScope{Reviewer: caller, Offer: offer}, ValidationSequence: 1, Proposal: bc.UC01EarlyScenarioProposal{Reviewer: caller, Terms: terms}, Verified: bc.UC01VerifiedEarlyScenario{Revision: src.Revision, Terms: terms}}
			if which == "wrong reviewer" {
				checked.Proposal.Reviewer.PrincipalId = "another"
			}
			if which == "stale preflight" {
				checked.Verified.Terms.ClosureFingerprint = "stale"
			}
			show := dc.NewCheckedReviewHandler(dc.WithScenarioOffer(tx, checked))
			got, err := show(ctx, caller, api.ReadReviewOffer{StageName: "Needs"})
			if err != nil || got.Offer == nil {
				t.Fatalf("presentation %+v %v", got, err)
			}
			valid := which != "stale preflight" && which != "wrong reviewer"
			if (got.ProposedScenario != nil) != valid {
				t.Fatalf("unexpected scenario %+v", got)
			}
			target := bc.UC01EarlyTarget{AttemptId: "early", Revision: src.Revision, ScenarioId: terms.Request.ScenarioName}
			unavailable := func() {
				t.Helper()
				if record, _ := w.ReadScenarioAgreement(ctx, caller, target); record != nil {
					t.Fatal("unavailable agreement read")
				}
			}
			unavailable()
			response := api.DecideReviewOffer{OfferId: "check", DraftId: o.Draft.DraftId, Choice: "approve"}
			if valid && which != "absent" {
				response.ScenarioDecision = &api.UC01ProtectedScenarioDecision{Agreed: which != "decline", ReviewedTerms: *got.ProposedScenario}
			}
			if which == "changed terms" {
				response.ScenarioDecision.ReviewedTerms.BoundInputs = "speed=3"
			}
			want := api.UC01OutcomeAccepted
			if which == "withhold" {
				response.Choice = "withhold"
				want = api.UC01OutcomeQuestion
			}
			// Rebuild the owner so that only the durable presentation can bind the decision.
			handle := dc.NewCheckedReviewHandler(dc.RegisteredReviewTransaction(reg, validation, w.Review))
			decision, err := handle(ctx, caller, response)
			if err != nil || decision.Outcome != want {
				t.Fatalf("draft decision %+v %v", decision, err)
			}
			if which != "accept" && which != "withhold" {
				unavailable()
				return
			}
			if decision.ScenarioOutcome != api.UC01ScenarioAgreementOutcomeRecorded {
				t.Fatalf("agreement missing %+v", decision)
			}
			record, err := w.ReadScenarioAgreement(ctx, caller, target)
			if err != nil || record == nil || record.Accepted == nil || record.Accepted.Verified.Terms != terms {
				t.Fatalf("read %+v %v", record, err)
			}
			replay, err := handle(ctx, caller, response)
			if err != nil || replay.ScenarioOutcome != api.UC01ScenarioAgreementOutcomeDuplicate {
				t.Fatalf("duplicate %+v %v", replay, err)
			}
			target.ScenarioId = "other"
			unavailable()
			target.ScenarioId = terms.Request.ScenarioName
			if which == "withhold" {
				head, err := w.DraftHead(ctx, a, bc.UC01DraftPreparationRead{StageName: "Needs", Exchange: bc.EvidenceExchange{InvocationId: "change", RequestId: "read"}}, designCheck())
				if err != nil || head.Correction == nil {
					t.Fatal("missing correction", err)
				}
				o.Commit.ExpectedDesignVersion = head.Version
				o.Commit.ExpectedPrevious = &src.Revision
				o.Commit.Source.Overlay = []bc.SourceFile{{Path: "model/main.sysml", Contents: "package Pump { part def Motor; }"}}
				o.Draft.Revision.RevisionKey = "corrected"
				o.Draft.Revision.Fingerprint = draftDigest(draftJSON(t, o.Commit.Source.Overlay))
				o.Commit.Source.Revision = o.Draft.Revision
				o.Work.Candidate.Fingerprint = o.Draft.Revision.Fingerprint
				before := head.Ledger
				head.Ledger.Working = []api.UC01Draft{o.Draft}
				head.Ledger.CommittedKeys = append(head.Ledger.CommittedKeys, "corrected")
				o.Reassessed = &head.Ledger
				o.Correction = head.Correction
				o.Pending = head.Read.Schedule.PendingStages
				if _, err := w.Edit(o)(ctx, a, designCheck); err == nil {
					t.Fatal("unwitnessed correction succeeded")
				}
				notice := bc.UC01ScenarioAgreementRetirement{Previous: checked.Scope, Cause: bc.UC01ScenarioRetirementCauseSuperseded}
				o.Reassessment = &designwork.Reassessment{Before: before, After: head.Ledger, ScenarioUpdates: &bc.UC01ScenarioAgreementUpdates{
					Changes:       []bc.UC01ScenarioAgreementChange{{Expected: &checked.Scope, RetireAgreement: &notice}},
					CheckedOffers: []bc.UC01CheckedScenarioOffer{checked}, RetirementWitnesses: []bc.UC01ScenarioAgreementRetirement{notice},
				}}
				if _, err := w.Edit(o)(ctx, a, designCheck); err != nil {
					t.Fatal("correction failed", err)
				}
				prior, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, store.db, "proj", "", "", scenarioReviewKind, "Needs")
				if err != nil || prior == nil || prior.RetiredBy == nil || prior.RetiredBy.Cause != bc.UC01ScenarioRetirementCauseSuperseded {
					t.Fatal("committed correction did not retire prior agreement", err)
				}
				unavailable()
			}
			if which == "accept" {
				entered := false
				check := func(r *bc.UC01ScenarioAgreementRecord) error {
					entered = true
					if r.Accepted == nil || r.Accepted.Verified.Terms != terms || store.db.Stats().InUse != 1 {
						t.Fatal("entry must observe agreement inside live Records transaction")
					}
					return nil
				}
				if err := w.WithScenarioAgreement(ctx, caller, target, check); err != nil || !entered {
					t.Fatal("current entry unavailable", err)
				}
				entry, cancel := context.WithCancel(ctx)
				defer cancel()
				if err := w.WithScenarioAgreement(entry, caller, target, func(*bc.UC01ScenarioAgreementRecord) error {
					cancel()
					wait, stop := context.WithTimeout(ctx, 50*time.Millisecond)
					defer stop()
					conn, err := store.db.Conn(wait)
					if err == nil {
						conn.Close()
						t.Fatal("canceled transaction released before entry stopped")
					}
					if wait.Err() != context.DeadlineExceeded {
						t.Fatal(err)
					}
					return nil
				}); err != nil {
					t.Fatal(err)
				}
				entered = false
				reopened, err := handle(ctx, caller, api.ReopenApprovedStage{ApprovedRevision: src.Revision})
				if err != nil || reopened.Outcome != api.UC01OutcomeAccepted {
					t.Fatal(reopened, err)
				}
				if err := w.WithScenarioAgreement(ctx, caller, target, check); err == nil || entered {
					t.Fatal("entered after reopen")
				}
				unavailable()
			}
		})
	}
}

func TestScenarioReviewRejectsUnwitnessedReopen(t *testing.T) {
	ctx := t.Context()
	store, _, _, _ := draftFixture(t)
	revision := api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "revision-1", Fingerprint: "sha256:reviewed"}
	record := &bc.UC01ScenarioAgreementRecord{
		Review:   bc.UC01ScenarioReviewScope{Offer: api.UC01ApprovalOffer{Draft: api.UC01Draft{Revision: revision}}},
		Accepted: &bc.UC01AcceptedEarlyScenario{},
	}
	seed, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeDesignRows(ctx, seed, "proj", []designRow{{scenarioReviewKind, revision.StageName, record}}); err != nil {
		seed.Rollback()
		t.Fatal(err)
	}
	if err := seed.Commit(); err != nil {
		t.Fatal(err)
	}

	next, err := json.Marshal(scenarioReviewState{Reopened: &revision})
	if err != nil {
		t.Fatal(err)
	}
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	err = settleScenarioReview(ctx, tx, "proj", bc.UC01DraftValidationRegistration{}, &bc.UC01ReviewLedger{}, nil, next)
	if err == nil {
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		t.Fatal("retired an accepted scenario without its protected reviewer and offer")
	}
	if err != errDraftDenied {
		t.Fatalf("unwitnessed reopening error = %v, want %v", err, errDraftDenied)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	got, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, store.db, "proj", "", "", scenarioReviewKind, revision.StageName)
	if err != nil || got == nil || got.RetiredBy != nil || got.Accepted == nil {
		t.Fatalf("denied reopening changed accepted scenario: record=%+v err=%v", got, err)
	}
}

func TestScenarioReviewRetirementDelivery(t *testing.T) {
	ctx := t.Context()
	store, _, _, _ := draftFixture(t)
	caller := api.AuthenticatedCaller{PrincipalId: "engineer", Role: api.CallerRoleEngineer, ProjectId: "proj"}
	offer := api.UC01ApprovalOffer{OfferId: "offer-1", Draft: api.UC01Draft{DraftId: "draft-1", Revision: api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "revision-1", Fingerprint: "sha256:reviewed"}, Slices: modelvalue.Nonempty[api.UC01ArtifactSlice]{{SliceId: "slice", ModelPart: api.UC01ModelPartRequirements}}}}
	revision := offer.Draft.Revision
	scope := bc.UC01ScenarioReviewScope{Reviewer: caller, Offer: offer}
	checked := bc.UC01CheckedScenarioOffer{Scope: scope, ValidationSequence: 1, Proposal: bc.UC01EarlyScenarioProposal{Reviewer: caller}, Verified: bc.UC01VerifiedEarlyScenario{Revision: revision}}
	retirement := bc.UC01ScenarioAgreementRetirement{Previous: scope, Cause: bc.UC01ScenarioRetirementCauseReopened}
	record := &bc.UC01ScenarioAgreementRecord{Review: scope, CheckedOffer: &checked, Accepted: &bc.UC01AcceptedEarlyScenario{ReviewedOffer: offer, ReviewedScenario: checked.Proposal, Verified: checked.Verified}}
	seed, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeDesignRows(ctx, seed, "proj", []designRow{{scenarioReviewKind, "Needs", record}}); err != nil {
		seed.Rollback()
		t.Fatal(err)
	}
	if err := seed.Commit(); err != nil {
		t.Fatal(err)
	}
	updates := bc.UC01ScenarioAgreementUpdates{
		Changes:             modelvalue.Nonempty[bc.UC01ScenarioAgreementChange]{{Expected: &scope, RetireAgreement: &retirement}},
		CheckedOffers:       modelvalue.List[bc.UC01CheckedScenarioOffer]{checked},
		RetirementWitnesses: modelvalue.List[bc.UC01ScenarioAgreementRetirement]{retirement},
	}
	ownerState, err := json.Marshal(struct {
		Reviewer        api.AuthenticatedCaller
		Presented       *api.UC01ApprovalOffer
		Scenario        *bc.UC01ScenarioAgreementRecord
		Reopened        *api.UC01RevisionBinding
		ScenarioUpdates bc.UC01ScenarioAgreementUpdates
	}{Reviewer: caller, Presented: &offer, Scenario: record, Reopened: &revision, ScenarioUpdates: updates})
	if err != nil {
		t.Fatal(err)
	}
	settle := func(updates []byte) error {
		t.Helper()
		tx, err := store.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		ledger := &bc.UC01ReviewLedger{Approved: modelvalue.List[bc.UC01ApprovedDraft]{{ReviewedOffer: offer}}}
		if err := settleScenarioReview(ctx, tx, "proj", bc.UC01DraftValidationRegistration{}, ledger, nil, updates); err != nil {
			tx.Rollback()
			return err
		}
		return tx.Commit()
	}
	if err := settle(ownerState); err != nil {
		t.Fatal("matching retirement notice was denied", err)
	}
	retired, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, store.db, "proj", "", "", scenarioReviewKind, "Needs")
	if err != nil || retired == nil || retired.Accepted != nil || retired.RetiredBy == nil ||
		!sameScenarioValue(retired.RetiredBy, &retirement) || !sameScenarioValue(retired.CheckedOffer, &checked) || !sameScenarioValue(&retired.Review, &scope) {
		t.Fatalf("matching delivery did not clear authority and preserve its witness: record=%+v err=%v", retired, err)
	}
	if err := settle(ownerState); err != nil {
		t.Fatal("matching replay was denied", err)
	}
	replayed, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, store.db, "proj", "", "", scenarioReviewKind, "Needs")
	if err != nil || replayed == nil || replayed.Accepted != nil || !sameScenarioValue(replayed.RetiredBy, &retirement) {
		t.Fatalf("replay changed retirement history: record=%+v err=%v", replayed, err)
	}

	store2, _, _, _ := draftFixture(t)
	seed, err = store2.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeDesignRows(ctx, seed, "proj", []designRow{{scenarioReviewKind, "Needs", record}}); err != nil {
		seed.Rollback()
		t.Fatal(err)
	}
	if err := seed.Commit(); err != nil {
		t.Fatal(err)
	}
	stale := retirement
	stale.Previous.Offer.Draft.Revision.Fingerprint = "sha256:stale"
	conflicting, err := json.Marshal(struct {
		Reviewer        api.AuthenticatedCaller
		Presented       *api.UC01ApprovalOffer
		Scenario        *bc.UC01ScenarioAgreementRecord
		Reopened        *api.UC01RevisionBinding
		ScenarioUpdates bc.UC01ScenarioAgreementUpdates
	}{Reviewer: caller, Presented: &offer, Scenario: record, Reopened: &revision, ScenarioUpdates: bc.UC01ScenarioAgreementUpdates{
		Changes:             modelvalue.Nonempty[bc.UC01ScenarioAgreementChange]{{Expected: &scope, RetireAgreement: &stale}},
		CheckedOffers:       modelvalue.List[bc.UC01CheckedScenarioOffer]{checked},
		RetirementWitnesses: modelvalue.List[bc.UC01ScenarioAgreementRetirement]{stale},
	}})
	if err != nil {
		t.Fatal(err)
	}
	tx, err := store2.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	ledger := &bc.UC01ReviewLedger{Approved: modelvalue.List[bc.UC01ApprovedDraft]{{ReviewedOffer: offer}}}
	if err := settleScenarioReview(ctx, tx, "proj", bc.UC01DraftValidationRegistration{}, ledger, nil, conflicting); err == nil {
		tx.Rollback()
		t.Fatal("conflicting revision retirement was accepted")
	} else {
		tx.Rollback()
	}
	unchanged, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, store2.db, "proj", "", "", scenarioReviewKind, "Needs")
	if err != nil || unchanged == nil || unchanged.Accepted == nil || unchanged.RetiredBy != nil {
		t.Fatalf("conflicting notice changed accepted authority: record=%+v err=%v", unchanged, err)
	}
}
