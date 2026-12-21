package designcontrol

import (
	"context"
	"slices"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func completionFixture() (bc.UC01ReviewLedger, owner.UC01FinalValidationPlan) {
	d := reviewedDraft("Design")
	d.Slices = nil
	r := api.UC01RevisionBinding{StageName: "Final validation", RevisionKey: "final", Fingerprint: "assembled"}
	plan := owner.UC01FinalValidationPlan{Assembled: owner.UC01Assembly{CandidateId: "combined", Revision: r}, AgreedIds: []string{"scenario"}}
	for _, part := range []api.UC01ModelPart{api.UC01ModelPartNeedsAndUseCases, api.UC01ModelPartRequirements, api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartBehaviour, api.UC01ModelPartVerificationCases} {
		slice := api.UC01ArtifactSlice{SliceId: string(part), ModelPart: part}
		d.Slices = append(d.Slices, slice)
		plan.Assembled.Manifest = append(plan.Assembled.Manifest, owner.UC01AssemblySlice{Slice: slice, SourceRevision: d.Revision})
	}
	plan.Validation = bc.UC01ValidationAttempt{AttemptId: "final-check", Sequence: 2, Checked: r, ChecksRun: []bc.UC01CheckKind{bc.UC01CheckKindModelRules, bc.UC01CheckKindComponentCycles, bc.UC01CheckKindRequiredApis}, Disposition: bc.UC01ValidationStatePassed, Completed: &bc.DraftValidationEvent{Sequence: 2, DraftFingerprint: r.Fingerprint, ChecksPassed: true}}
	plan.TraceEvidence = &owner.UC01FinalTraceEvidence{Checked: r, AttemptId: "final-check", Sequence: 2, NeedsTraceable: true, VerificationExpected: true}
	approval := bc.UC01ApprovedDraft{ReviewedOffer: api.UC01ApprovalOffer{OfferId: "checked", Draft: d}}
	return bc.UC01ReviewLedger{Working: []api.UC01Draft{d}, Approved: []bc.UC01ApprovedDraft{approval}, AttemptIds: []string{"checked"}, LastValidationSequence: 1}, plan
}

func TestCompleteDesign(t *testing.T) {
	for _, missing := range []string{"part", "stale", "approval", "references", "rules", "cycles", "api", "need", "case", "simulation", "architecture", "behaviour", "simplicity", "agent", "none"} {
		t.Run(missing, func(t *testing.T) {
			ledger, plan := completionFixture()
			switch missing {
			case "part":
				plan.Assembled.Manifest = plan.Assembled.Manifest[1:]
			case "stale":
				ledger.Working[0].Revision.Fingerprint = "changed"
			case "approval":
				ledger.Revalidate = []string{"Design"}
			case "references":
				plan.Validation.Completed.ChecksPassed = false
			case "rules":
				plan.Validation.ChecksRun = plan.Validation.ChecksRun[1:]
			case "cycles":
				plan.Validation.ChecksRun = slices.Delete(plan.Validation.ChecksRun, 1, 2)
			case "api":
				plan.Validation.ChecksRun = plan.Validation.ChecksRun[:2]
			case "need":
				plan.TraceEvidence.NeedsTraceable = false
			case "case":
				plan.TraceEvidence.VerificationExpected = false
			}
			var calls []string
			run := func(ctx context.Context, r api.UC01RevisionBinding, id string) (owner.UC01AgreedScenario, error) {
				calls = append(calls, "run")
				if r != plan.Assembled.Revision || id != "scenario" {
					t.Fatal("wrong scenario")
				}
				return owner.UC01AgreedScenario{ScenarioId: id, Request: api.SimulationRequest{ScenarioName: "night"}, ObservedRevision: r, Disposition: bc.UC01ExecutionStateCompleted, ExpectedBehaviourObserved: missing != "simulation"}, nil
			}
			confirm := func(ctx context.Context, offer owner.UC01FinalOffer) (owner.UC01FinalReply, error) {
				calls = append(calls, "review")
				if offer.Assembly.Revision != plan.Assembled.Revision || len(offer.Simulations.Results) != 1 {
					t.Fatal("wrong offer")
				}
				approval := owner.UC01ApprovalReply{Responder: bc.UC01ActorEngineer, Choice: owner.UC01DecisionApprove, OfferId: offer.ApprovalOffer.OfferId, DraftId: offer.ApprovalOffer.Draft.DraftId}
				if missing == "agent" {
					approval.Responder = bc.UC01ActorAgent
				}
				return owner.UC01FinalReply{Response: approval, ArchitectureReviewed: missing != "architecture", ExpectedBehaviourConfirmed: missing != "behaviour", SimplicityConfirmed: missing != "simplicity"}, nil
			}
			result, err := CompleteDesign(t.Context(), []string{"Design", "Final validation"}, ledger, plan, run, confirm)
			if err != nil {
				t.Fatal(err)
			}
			if ledger.LastValidationSequence != 1 || len(ledger.Approved) != 1 {
				t.Fatal("checkpoint changed")
			}
			if missing == "none" {
				if result.Outcome != api.UC01OutcomeComplete || !slices.Equal(calls, []string{"run", "review"}) {
					t.Fatalf("%+v %v", result, calls)
				}
			} else if result.Outcome == api.UC01OutcomeComplete || result.Reason == "" {
				t.Fatalf("%+v", result)
			}
			if slices.Contains([]string{"part", "stale", "approval", "references", "rules", "cycles", "api", "need", "case"}, missing) && len(calls) > 0 {
				t.Fatalf("premature side effect %v", calls)
			}
			if missing == "simulation" && !slices.Equal(calls, []string{"run"}) {
				t.Fatalf("simulation failure calls %v", calls)
			}
		})
	}
}
