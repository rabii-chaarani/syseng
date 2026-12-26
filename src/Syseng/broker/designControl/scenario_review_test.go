package designcontrol

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func scenarioUpdatesFromState(t *testing.T, raw []byte) *bc.UC01ScenarioAgreementUpdates {
	t.Helper()
	var state struct {
		ScenarioUpdates *bc.UC01ScenarioAgreementUpdates
	}
	if err := json.Unmarshal(raw, &state); err != nil {
		t.Fatal(err)
	}
	return state.ScenarioUpdates
}

func TestRegisteredReviewProjectsExactReopenRetirement(t *testing.T) {
	caller := api.AuthenticatedCaller{PrincipalId: "engineer", Role: api.CallerRoleEngineer, ProjectId: "proj"}
	revision := api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "revision-1", Fingerprint: "sha256:reviewed"}
	offer := api.UC01ApprovalOffer{OfferId: "offer-1", Draft: api.UC01Draft{DraftId: "draft-1", Revision: revision, Slices: modelvalue.Nonempty[api.UC01ArtifactSlice]{{SliceId: "slice", ModelPart: api.UC01ModelPartRequirements}}}}
	scope := bc.UC01ScenarioReviewScope{Reviewer: caller, Offer: offer}
	checked := bc.UC01CheckedScenarioOffer{Scope: scope, ValidationSequence: 1, Proposal: bc.UC01EarlyScenarioProposal{Reviewer: caller}, Verified: bc.UC01VerifiedEarlyScenario{Revision: revision}}
	validation := bc.UC01ValidationAttempt{AttemptId: offer.OfferId, Sequence: 1, Checked: revision}
	reg := bc.UC01DraftValidationRegistration{Validation: bc.UC01DraftValidationIdentity{AttemptId: offer.OfferId, Sequence: 1}, Source: bc.UC01WorkingDraftSource{Revision: revision}}
	ledger := bc.UC01ReviewLedger{Working: modelvalue.List[api.UC01Draft]{offer.Draft}, Approved: modelvalue.List[bc.UC01ApprovedDraft]{{ReviewedOffer: offer}}, CommittedKeys: modelvalue.List[string]{revision.RevisionKey}, AttemptIds: modelvalue.List[string]{offer.OfferId}, LastValidationSequence: 1}
	prior, err := json.Marshal(CheckedReview{Reviewer: caller, Validation: validation, Ledger: ledger, Presented: &offer, Scenario: &bc.UC01ScenarioAgreementRecord{Review: scope, CheckedOffer: &checked}})
	if err != nil {
		t.Fatal(err)
	}
	var before CheckedReview
	if err := json.Unmarshal(prior, &before); err != nil {
		t.Fatal(err)
	}
	if before.scenarioReopeningUpdates(revision) == nil {
		t.Fatal("valid protected reopening did not produce a retirement update")
	}
	direct := before
	if receipt := direct.review(api.ReopenApprovedStage{ApprovedRevision: revision}); receipt.Outcome != api.UC01OutcomeAccepted {
		t.Fatalf("direct owner reopen: %+v", receipt)
	}
	var restored registeredReviewState
	if err := json.Unmarshal(prior, &restored); err != nil || restored.Scenario == nil || restored.Presented == nil {
		t.Fatalf("private review snapshot lost its scenario scope: state=%+v err=%v", restored, err)
	}
	if !sameScenarioWireValue(restored.CheckedReview, before) {
		t.Fatalf("registered review snapshot changed: got=%+v want=%+v", restored.CheckedReview, before)
	}
	var persisted []byte
	transaction := RegisteredReviewTransaction(reg, validation, func(_ context.Context, _ api.AuthenticatedCaller, _ bc.UC01DraftValidationRegistration, apply func(*bc.UC01ReviewLedger, []byte, []string) ([]byte, error)) error {
		next, err := apply(&ledger, prior, []string{"Needs"})
		persisted = next
		return err
	})
	receipt, err := transaction(t.Context(), caller, func(state *CheckedReview) api.ReviewReceipt {
		if state.scenarioReopeningUpdates(revision) == nil {
			t.Fatal("transaction owner lost exact reopening evidence")
		}
		return state.review(api.ReopenApprovedStage{ApprovedRevision: revision})
	})
	if err != nil || receipt.Outcome != api.UC01OutcomeAccepted || receipt.ScenarioOutcome != api.UC01ScenarioAgreementOutcomeRetired {
		t.Fatalf("reopen %+v %v", receipt, err)
	}
	updates := scenarioUpdatesFromState(t, persisted)
	retirement := bc.UC01ScenarioAgreementRetirement{Previous: scope, Cause: bc.UC01ScenarioRetirementCauseReopened}
	if updates == nil || len(updates.Changes) != 1 || len(updates.RetirementWitnesses) != 1 ||
		!sameScenarioWireValue(updates.Changes[0].Expected, &scope) || !sameScenarioWireValue(updates.Changes[0].RetireAgreement, &retirement) ||
		!sameScenarioWireValue(updates.RetirementWitnesses[0], retirement) || len(updates.CheckedOffers) != 1 || !sameScenarioWireValue(updates.CheckedOffers[0], checked) {
		var stored registeredReviewState
		_ = json.Unmarshal(persisted, &stored)
		t.Fatalf("reopening did not project the exact protected review: updates=%+v reopened=%v scenario=%v presented=%v", updates, stored.Reopened, stored.Scenario != nil, stored.Presented != nil)
	}
}

func TestReassessCommitProjectsOnlyRealScenarioSupersession(t *testing.T) {
	caller := api.AuthenticatedCaller{PrincipalId: "engineer", Role: api.CallerRoleEngineer, ProjectId: "proj"}
	a := reviewedDraft("A")
	b := reviewedDraft("B", a.Revision)
	c := reviewedDraft("C", b.Revision)
	d := reviewedDraft("D", a.Revision)
	e := reviewedDraft("E", c.Revision)
	order := []string{"A", "B", "C", "D", "E"}
	ledger := bc.UC01ReviewLedger{}
	for _, draft := range []api.UC01Draft{a, b, c, d, e} {
		offer := api.UC01ApprovalOffer{Draft: draft, OfferId: "offer-" + draft.Revision.StageName}
		ledger.Working = append(ledger.Working, draft)
		ledger.CommittedKeys = append(ledger.CommittedKeys, draft.Revision.RevisionKey)
		ledger.Approved = append(ledger.Approved, bc.UC01ApprovedDraft{ReviewedOffer: offer})
	}
	offer := ledger.Approved[2].ReviewedOffer
	scope := bc.UC01ScenarioReviewScope{Reviewer: caller, Offer: offer}
	checked := bc.UC01CheckedScenarioOffer{Scope: scope, ValidationSequence: 1, Proposal: bc.UC01EarlyScenarioProposal{Reviewer: caller}, Verified: bc.UC01VerifiedEarlyScenario{Revision: c.Revision}}
	dependentOffer := ledger.Approved[4].ReviewedOffer
	dependentScope := bc.UC01ScenarioReviewScope{Reviewer: caller, Offer: dependentOffer}
	dependentChecked := bc.UC01CheckedScenarioOffer{Scope: dependentScope, ValidationSequence: 1, Proposal: bc.UC01EarlyScenarioProposal{Reviewer: caller}, Verified: bc.UC01VerifiedEarlyScenario{Revision: e.Revision}}
	state := CheckedReview{Reviewer: caller, Ledger: ledger, Presented: &offer, Scenario: &bc.UC01ScenarioAgreementRecord{Review: scope, CheckedOffer: &checked}, scenarioRecords: []bc.UC01ScenarioAgreementRecord{{Review: scope, CheckedOffer: &checked}, {Review: dependentScope, CheckedOffer: &dependentChecked}}}
	if reopened := state.review(api.ReopenApprovedStage{ApprovedRevision: b.Revision}); reopened.Outcome != api.UC01OutcomeAccepted {
		t.Fatalf("reopen before reassessment: %+v", reopened)
	}
	changed := b
	changed.Revision.RevisionKey = "revision-B-next"
	changed.Revision.Fingerprint = "sha256:corrected"
	affected, err := state.ReassessCommit(t.Context(), order, changed)
	if err != nil || !slices.Equal(affected, []string{"C", "E"}) {
		t.Fatalf("reassessment stages=%v err=%v", affected, err)
	}
	updates := state.scenarioUpdates
	retirement := bc.UC01ScenarioAgreementRetirement{Previous: scope, Cause: bc.UC01ScenarioRetirementCauseSuperseded}
	dependentRetirement := bc.UC01ScenarioAgreementRetirement{Previous: dependentScope, Cause: bc.UC01ScenarioRetirementCauseSuperseded}
	if updates == nil || len(updates.Changes) != 2 || len(updates.RetirementWitnesses) != 2 || len(updates.CheckedOffers) != 2 ||
		!sameScenarioWireValue(updates.Changes[0].Expected, &scope) || !sameScenarioWireValue(updates.Changes[0].RetireAgreement, &retirement) ||
		!sameScenarioWireValue(updates.RetirementWitnesses[0], retirement) || !sameScenarioWireValue(updates.CheckedOffers[0], checked) ||
		!sameScenarioWireValue(updates.Changes[1].Expected, &dependentScope) || !sameScenarioWireValue(updates.Changes[1].RetireAgreement, &dependentRetirement) ||
		!sameScenarioWireValue(updates.RetirementWitnesses[1], dependentRetirement) || !sameScenarioWireValue(updates.CheckedOffers[1], dependentChecked) {
		t.Fatalf("committed reassessment did not project exact supersession: %+v", updates)
	}
}
