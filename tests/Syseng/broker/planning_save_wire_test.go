package broker_test

import (
	"encoding/base64"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestPlanningSavePayloadIdentityBindsTheOrderedWireTuple(t *testing.T) {
	caller := contracts.AuthenticatedCaller{ProjectId: "p", PrincipalId: "c", Role: contracts.CallerRoleEngineer}
	record := brokercontracts.RequestEvidence{
		RequestId: "q", CallerId: "c", ModelRevision: "r", Closed: true, ScenarioSelections: []string{"B", "A"},
		RulesUsed: []brokercontracts.ResolvedPlanningRule{
			{Content: "ordered", PrerequisiteLinks: []brokercontracts.PrerequisiteLink{{Dependent: "B", Prerequisite: "A"}}},
		},
		Plan: &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{
			{SourceElement: "A"}, {SourceElement: "B", Prerequisites: []string{"A"}},
		}},
	}
	got, err := brokercontracts.PlanningSavePayloadIdentity(caller, nil, record)
	const expected = "4678b02cbbfa4c70e7f2e9660b2ff82137b9d6f67b949a920fb8222afd3afb0b"
	if err != nil || got != expected {
		t.Fatalf("payload identity = %q, %v, want %q", got, err, expected)
	}
	record.Plan.Tasks[0], record.Plan.Tasks[1] = record.Plan.Tasks[1], record.Plan.Tasks[0]
	changed, err := brokercontracts.PlanningSavePayloadIdentity(caller, nil, record)
	if err != nil || changed == expected {
		t.Fatalf("reordered tasks produced %q, %v", changed, err)
	}
	record.Plan.Tasks[0].SourceElement = string([]byte{0xff})
	if _, err := brokercontracts.PlanningSavePayloadIdentity(caller, nil, record); err == nil {
		t.Fatal("the payload encoder accepted invalid original UTF-8")
	}
}

func TestPlanningStoreOutcomeRequiresExactOriginalDiagnostic(t *testing.T) {
	expected := brokercontracts.PlanningSaveExchange{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "call", RequestId: "save"},
		EffectId: "effect", PlanningRequestId: "q", PayloadId: "ordered",
	}
	detail := "  storage unavailable ☃  "
	raw := base64.StdEncoding.EncodeToString([]byte(detail))
	receipt := &brokercontracts.StoreReceipt{Blocker: &detail, PlanningResult: &brokercontracts.PlanningStoreResult{
		Saved: expected, ReceiptId: "receipt", Disposition: brokercontracts.PlanningStoreDispositionNotCommitted,
		DiagnosticBytesBase64: &raw,
	}}
	outcome, err := brokercontracts.VerifiedPlanningStoreOutcome(expected, receipt)
	if err != nil || outcome != brokercontracts.PlanningStoreDispositionNotCommitted {
		t.Fatalf("correlated store result = %q, %v", outcome, err)
	}
	changed := base64.StdEncoding.EncodeToString([]byte("storage unavailable ☃"))
	receipt.PlanningResult.DiagnosticBytesBase64 = &changed
	if _, err := brokercontracts.VerifiedPlanningStoreOutcome(expected, receipt); err == nil {
		t.Fatal("rewritten blocker bytes were accepted")
	}
	receipt.PlanningResult.DiagnosticBytesBase64 = &raw
	receipt.PlanningResult.Saved.PayloadId = "different"
	if _, err := brokercontracts.VerifiedPlanningStoreOutcome(expected, receipt); err == nil {
		t.Fatal("a different authorized payload was accepted")
	}
}

func TestPlanningPublicationIdentityUsesTheApprovedCompactTuple(t *testing.T) {
	caller := contracts.AuthenticatedCaller{ProjectId: "p", PrincipalId: "c", Role: contracts.CallerRoleEngineer}
	record := brokercontracts.RequestEvidence{
		RequestId: "q", CallerId: "c", ModelRevision: "r", Closed: true,
		Plan: &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{SourceElement: "A"}}},
	}
	payload, err := brokercontracts.PlanningSavePayloadIdentity(caller, nil, record)
	if err != nil {
		t.Fatal(err)
	}
	original := brokercontracts.PlanningSaveExchange{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "call", RequestId: "save"},
		Caller:   caller, EffectId: "call", PlanningRequestId: "q", PayloadId: payload,
	}
	receipt := &brokercontracts.StoreReceipt{Committed: true, PlanningResult: &brokercontracts.PlanningStoreResult{
		Saved: original, ReceiptId: "receipt", Disposition: brokercontracts.PlanningStoreDispositionCommitted,
	}}
	publication := &brokercontracts.PlanningReplyPublicationEvidence{
		Saved: original, StoreReceiptId: "receipt", AcceptedStateIdentity: payload, DeliveredToAdmittedCaller: true,
		DeliveredRequestId: "q", DeliveredPlan: record.Plan,
	}
	got, err := brokercontracts.VerifiedPlanningPublication(original, receipt, &record, publication)
	const expected = "b829d91639e9a0310dd737b11d8f40030b792cb49b57ec3f9f480c0dcd303fda"
	if err != nil || got != expected {
		t.Fatalf("publication identity = %q, %v, want %q", got, err, expected)
	}
}
