package projectRecords

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func finalReviewFixture(t *testing.T) (*PolicyStore, api.AgentAttempt, DraftWriter, api.AuthenticatedCaller) {
	t.Helper()
	s, a, w, _ := draftFixture(t)
	ctx := t.Context()
	version := "assembled-v1"
	stages := []string{"Needs", "Use cases", "Requirements and verification planning", "Behaviour, architecture and interfaces", "Completed verification cases"}
	parts := []api.UC01ModelPart{
		api.UC01ModelPartNeedsAndUseCases,
		api.UC01ModelPartNeedsAndUseCases,
		api.UC01ModelPartRequirements,
		api.UC01ModelPartArchitectureAndInterfaces,
		api.UC01ModelPartVerificationCases,
	}
	schedule := firstSchedule{Version: version, Schedule: bc.UC01DraftStageSchedule{
		EffectiveOrder: append(append([]string{}, stages...), "Final validation"),
		PendingStages:  []string{},
		FinalStage:     "Final validation",
	}}
	base := bc.BoundModelSelection{Scope: bc.EvidenceScope{ProjectId: "proj", SnapshotId: "snapshot"}, ModelEntry: "model/main.sysml"}
	ledger := bc.UC01ReviewLedger{LastValidationSequence: -1}
	var earlier []api.UC01RevisionBinding
	for i, stage := range stages {
		overlay := []bc.SourceFile{{Path: fmt.Sprintf("model/stage-%d.sysml", i), Contents: fmt.Sprintf("package Stage%d {}", i)}}
		raw, err := json.Marshal(overlay)
		if err != nil {
			t.Fatal(err)
		}
		revision := api.UC01RevisionBinding{StageName: stage, RevisionKey: fmt.Sprintf("revision-%d", i), Fingerprint: draftDigest(raw)}
		source := bc.UC01WorkingDraftSource{Base: base, Revision: revision, Overlay: overlay, ObservedInputs: append([]api.UC01RevisionBinding{}, earlier...)}
		draft := api.UC01Draft{
			DraftId:        fmt.Sprintf("draft-%d", i),
			Revision:       revision,
			Slices:         []api.UC01ArtifactSlice{{SliceId: stage, ModelPart: parts[i]}},
			Inputs:         append([]api.UC01RevisionBinding{}, earlier...),
			InputsObserved: true,
		}
		ledger.Approved = append(ledger.Approved, bc.UC01ApprovedDraft{ReviewedOffer: api.UC01ApprovalOffer{OfferId: fmt.Sprintf("registered-%d", i), Draft: draft}})
		if err := saveRecord(ctx, s.db, "proj", "", "", draftSource, stage, source); err != nil {
			t.Fatal(err)
		}
		earlier = append(earlier, revision)
	}
	for kind, value := range map[string]any{
		"design-version":            version,
		"uc01-draft-stage-schedule": schedule,
		designRecord:                ledger,
	} {
		if err := saveRecord(ctx, s.db, "proj", "", "", kind, "current", value); err != nil {
			t.Fatal(err)
		}
	}
	caller := api.AuthenticatedCaller{Role: api.CallerRoleEngineer, PrincipalId: "engineer", ProjectId: "proj"}
	return s, a, w, caller
}

func TestFinalReviewReservationSettlementReplayAndStatus(t *testing.T) {
	ctx := t.Context()
	s, attempt, w, caller := finalReviewFixture(t)
	if got, err := w.FinalStatus(ctx, attempt, designCheck()); err != nil || got != api.UC01OutcomeQuestion {
		t.Fatalf("initial final status = %q, %v; want question", got, err)
	}
	reservation := []byte(`{"draftId":"final-draft","withheld":false}`)
	if err := w.FinalReview(ctx, caller, "", func(head designwork.Head, previous []byte) ([]byte, string, bool, error) {
		if head.Version != "assembled-v1" || len(head.Sources) != 5 || previous != nil {
			t.Fatalf("initial final review inputs: version=%q sources=%d previous=%s", head.Version, len(head.Sources), previous)
		}
		return reservation, "final-attempt-1", false, nil
	}); err != nil {
		t.Fatal(err)
	}
	if got, err := w.FinalStatus(ctx, attempt, designCheck()); err != nil || got != api.UC01OutcomeQuestion {
		t.Fatalf("reserved final status = %q, %v; want question", got, err)
	}
	readCount := 0
	if err := w.FinalReview(ctx, caller, "", func(head designwork.Head, previous []byte) ([]byte, string, bool, error) {
		readCount++
		if !bytes.Equal(previous, reservation) || head.Version != "assembled-v1" {
			t.Fatalf("current review read changed: %s", previous)
		}
		return nil, "", false, nil
	}); err != nil || readCount != 1 {
		t.Fatalf("empty-id current review read = %d calls, %v", readCount, err)
	}
	settled := []byte(`{"decision":{"offerId":"final-attempt-1","draftId":"final-draft","choice":"approve"},"receipt":{"outcome":"accepted"},"withheld":false}`)
	if err := w.FinalReview(ctx, caller, "final-attempt-1", func(head designwork.Head, previous []byte) ([]byte, string, bool, error) {
		if !bytes.Equal(previous, reservation) {
			t.Fatalf("settlement did not receive exact reserved JSON: %s", previous)
		}
		return settled, "final-attempt-1", true, nil
	}); err != nil {
		t.Fatal(err)
	}
	if got, err := w.FinalStatus(ctx, attempt, designCheck()); err != nil || got != api.UC01OutcomeComplete {
		t.Fatalf("approved final status = %q, %v; want complete", got, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenPolicyStore(ctx, w.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	w.Store = reopened
	attempt = designAttempt(t, reopened)
	if got, err := w.FinalStatus(ctx, attempt, designCheck()); err != nil || got != api.UC01OutcomeComplete {
		t.Fatalf("replayed final status = %q, %v; want complete", got, err)
	}
	replayCalls := 0
	if err := w.FinalReview(ctx, caller, "final-attempt-1", func(head designwork.Head, previous []byte) ([]byte, string, bool, error) {
		replayCalls++
		if !bytes.Equal(previous, settled) {
			t.Fatalf("terminal replay lost exact saved JSON: %s", previous)
		}
		return nil, "", false, nil
	}); err != nil || replayCalls != 1 {
		t.Fatalf("terminal replay = %d calls, %v", replayCalls, err)
	}
	if err := w.FinalReview(ctx, caller, "final-attempt-1", func(head designwork.Head, previous []byte) ([]byte, string, bool, error) {
		return []byte(`{"decision":{"choice":"withhold"},"withheld":true}`), "final-attempt-1", true, nil
	}); err == nil {
		t.Fatal("changed terminal replay was accepted")
	}
	if _, err := reopened.db.ExecContext(ctx, "UPDATE project_records SET record_key='hidden' WHERE project_id=? AND record_type=?", caller.ProjectId, finalReviewAttemptRecord); err != nil {
		t.Fatal(err)
	}
	if got, _ := w.FinalStatus(ctx, attempt, designCheck()); got == api.UC01OutcomeComplete {
		t.Error("agent saw completion without a reservation")
	}
	if _, err := reopened.db.ExecContext(ctx, "UPDATE project_records SET record_key='final-attempt-1' WHERE project_id=? AND record_type=?", caller.ProjectId, finalReviewAttemptRecord); err != nil {
		t.Fatal(err)
	}
	// An incomplete settlement cannot prove the result after a lost reply.
	if _, err := reopened.db.ExecContext(ctx, "DELETE FROM project_records WHERE project_id=? AND record_type=?", caller.ProjectId, finalReviewCheckpointRecord); err != nil {
		t.Fatal(err)
	}
	if err := w.FinalReview(ctx, caller, "final-attempt-1", func(designwork.Head, []byte) ([]byte, string, bool, error) {
		t.Fatal("replayed settlement without its checkpoint")
		return nil, "", false, nil
	}); err == nil {
		t.Fatal("missing checkpoint did not block recovery")
	}
}

func TestFinalReviewWithholdingAllowsFreshUniqueOffer(t *testing.T) {
	ctx := t.Context()
	_, attempt, w, caller := finalReviewFixture(t)
	reservation := []byte(`{"draftId":"final-draft","withheld":false}`)
	if err := w.FinalReview(ctx, caller, "", func(_ designwork.Head, _ []byte) ([]byte, string, bool, error) {
		return reservation, "final-attempt-1", false, nil
	}); err != nil {
		t.Fatal(err)
	}
	withheld := []byte(`{"decision":{"offerId":"final-attempt-1","draftId":"final-draft","choice":"withhold"},"receipt":{"outcome":"question"},"withheld":true}`)
	if err := w.FinalReview(ctx, caller, "final-attempt-1", func(_ designwork.Head, previous []byte) ([]byte, string, bool, error) {
		if !bytes.Equal(previous, reservation) {
			t.Fatalf("withhold did not receive reserved state: %s", previous)
		}
		return withheld, "final-attempt-1", true, nil
	}); err != nil {
		t.Fatal(err)
	}
	if got, err := w.FinalStatus(ctx, attempt, designCheck()); err != nil || got != api.UC01OutcomeQuestion {
		t.Fatalf("withheld final status = %q, %v; want question", got, err)
	}
	fresh := []byte(`{"draftId":"fresh-final-draft","withheld":false}`)
	if err := w.FinalReview(ctx, caller, "", func(_ designwork.Head, previous []byte) ([]byte, string, bool, error) {
		if !bytes.Equal(previous, withheld) {
			t.Fatalf("fresh offer did not receive withheld record: %s", previous)
		}
		return fresh, "final-attempt-2", false, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := w.FinalReview(ctx, caller, "", func(_ designwork.Head, previous []byte) ([]byte, string, bool, error) {
		if !bytes.Equal(previous, fresh) {
			t.Fatalf("current offer after withholding = %s", previous)
		}
		return nil, "", false, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := w.FinalReview(ctx, caller, "", func(_ designwork.Head, _ []byte) ([]byte, string, bool, error) {
		return []byte(`{"draftId":"duplicate","withheld":false}`), "final-attempt-1", false, nil
	}); err == nil {
		t.Fatal("withheld attempt id was reused")
	}
}

func TestFinalReviewRejectsForeignAndOrdinaryAttemptIds(t *testing.T) {
	ctx := t.Context()
	s, _, w, caller := finalReviewFixture(t)
	foreign := caller
	foreign.PrincipalId = "other-engineer"
	called := false
	if err := w.FinalReview(ctx, foreign, "", func(_ designwork.Head, _ []byte) ([]byte, string, bool, error) {
		called = true
		return []byte(`{"draftId":"x","withheld":false}`), "foreign-attempt", false, nil
	}); err == nil || called {
		t.Fatal("foreign engineer was admitted")
	}
	ledger, err := readRecord[bc.UC01ReviewLedger](ctx, s.db, "proj", "", "", designRecord, "current")
	if err != nil || ledger == nil {
		t.Fatalf("read final test ledger: %+v %v", ledger, err)
	}
	ledger.AttemptIds = append(ledger.AttemptIds, "ordinary-attempt")
	if err := saveRecord(ctx, s.db, "proj", "", "", designRecord, "current", ledger); err != nil {
		t.Fatal(err)
	}
	registration := registeredDraft{Attempt: designAttempt(t, s), Receipt: bc.UC01DraftValidationRegistrationReceipt{Registration: bc.UC01DraftValidationRegistration{
		EffectId: "ordinary-effect", Validation: bc.UC01DraftValidationIdentity{AttemptId: "ordinary-attempt", Sequence: 1},
	}}}
	if err := saveRecord(ctx, s.db, "proj", "", "", registrationRecord, "ordinary-effect", registration); err != nil {
		t.Fatal(err)
	}
	if err := w.FinalReview(ctx, caller, "", func(_ designwork.Head, _ []byte) ([]byte, string, bool, error) {
		return []byte(`{"draftId":"collision","withheld":false}`), "ordinary-attempt", false, nil
	}); err == nil {
		t.Fatal("ordinary registration attempt id was reused")
	}
}

func TestFinalReviewOfferIDCannotBeReusedByOrdinaryRegistration(t *testing.T) {
	ctx := t.Context()
	s, attempt, w, caller := finalReviewFixture(t)
	ledger, err := readRecord[bc.UC01ReviewLedger](ctx, s.db, "proj", "", "", designRecord, "current")
	if err != nil || ledger == nil || len(ledger.Approved) == 0 {
		t.Fatalf("read final test ledger: %+v %v", ledger, err)
	}
	working := ledger.Approved[len(ledger.Approved)-1].ReviewedOffer.Draft
	ledger.Working = append(ledger.Working, working)
	if err := saveRecord(ctx, s.db, "proj", "", "", designRecord, "current", ledger); err != nil {
		t.Fatal(err)
	}
	source, err := readRecord[bc.UC01WorkingDraftSource](ctx, s.db, "proj", "", "", draftSource, working.Revision.StageName)
	if err != nil || source == nil {
		t.Fatalf("read registration source: %+v %v", source, err)
	}
	version, err := readRecord[string](ctx, s.db, "proj", "", "", "design-version", "current")
	if err != nil || version == nil {
		t.Fatalf("read design version: %+v %v", version, err)
	}
	if err := w.FinalReview(ctx, caller, "", func(_ designwork.Head, _ []byte) ([]byte, string, bool, error) {
		return []byte(`{"draftId":"final-draft","withheld":false}`), "ordinary-validation", false, nil
	}); err != nil {
		t.Fatal(err)
	}
	registration := bc.UC01DraftValidationRegistration{
		Exchange:              bc.EvidenceExchange{InvocationId: "ordinary-invocation", RequestId: "ordinary-request"},
		EffectId:              "ordinary-effect",
		ExpectedDesignVersion: *version,
		Source:                *source,
		Validation:            bc.UC01DraftValidationIdentity{AttemptId: "ordinary-validation", Sequence: 1},
	}
	if err := w.Register(ctx, attempt, registration, designCheck()); err == nil {
		t.Fatal("ordinary validation reused a reserved final-review attempt ID")
	}
	if exists, err := recordExists(ctx, s.db, api.AuthenticatedCaller{ProjectId: "proj"}, registrationRecord, registration.EffectId); err != nil || exists {
		t.Fatalf("colliding ordinary registration persisted: exists=%t err=%v", exists, err)
	}
}

func TestFinalReviewRequiresCurrentAssemblyOnDecision(t *testing.T) {
	ctx := t.Context()
	_, _, w, caller := finalReviewFixture(t)
	reservation := []byte(`{"draftId":"final-draft","withheld":false}`)
	if err := w.FinalReview(ctx, caller, "", func(_ designwork.Head, _ []byte) ([]byte, string, bool, error) {
		return reservation, "final-attempt-1", false, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := saveRecord(ctx, w.Store.db, caller.ProjectId, "", "", "design-version", "current", "changed-version"); err != nil {
		t.Fatal(err)
	}
	called := false
	if err := w.FinalReview(ctx, caller, "final-attempt-1", func(_ designwork.Head, _ []byte) ([]byte, string, bool, error) {
		called = true
		return []byte(`{"decision":{"offerId":"final-attempt-1","draftId":"final-draft","choice":"approve"},"withheld":false}`), "final-attempt-1", true, nil
	}); err == nil || called {
		t.Fatal("stale final decision reached callback")
	}
	if got, err := w.FinalStatus(ctx, designAttempt(t, w.Store), designCheck()); err != nil || got != api.UC01OutcomeQuestion {
		t.Fatalf("stale final status = %q, %v; want question", got, err)
	}
}

func TestFinalReviewRequiresDurableReservation(t *testing.T) {
	ctx := t.Context()
	s, _, w, caller := finalReviewFixture(t)
	if err := w.FinalReview(ctx, caller, "", func(designwork.Head, []byte) ([]byte, string, bool, error) {
		return []byte(`{"withheld":false}`), "reserved", false, nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM project_records WHERE project_id=? AND record_type=?", caller.ProjectId, finalReviewAttemptRecord); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"reserved", ""} {
		called := false
		err := w.FinalReview(ctx, caller, id, func(designwork.Head, []byte) ([]byte, string, bool, error) {
			called = true
			return nil, "", false, nil
		})
		if err == nil || called {
			t.Errorf("review %q proceeded without durable reservation", id)
		}
	}
}
