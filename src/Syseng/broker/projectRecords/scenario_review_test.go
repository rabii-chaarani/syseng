package projectRecords

import (
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestScenarioReview(t *testing.T) {
	for _, which := range []string{"accept", "withhold", "decline", "changed terms", "wrong reviewer", "stale preflight", "absent"} {
		t.Run(which, func(t *testing.T) {
			ctx := t.Context()
			_, a, w, o := draftFixture(t)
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
			if which == "accept" {
				reopened, err := handle(ctx, caller, api.ReopenApprovedStage{ApprovedRevision: src.Revision})
				if err != nil || reopened.Outcome != api.UC01OutcomeAccepted {
					t.Fatal(reopened, err)
				}
				unavailable()
			}
		})
	}
}
