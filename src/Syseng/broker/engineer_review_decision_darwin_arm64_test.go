//go:build darwin && arm64

package broker

import (
	"encoding/json"
	"strings"
	"testing"

	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestDecodeEngineerReviewDecisionFinalConfirmation(t *testing.T) {
	payload := json.RawMessage(`{"offerId":"offer-1","draftId":"draft-1","choice":"approve","finalConfirmation":{"architectureReviewed":true,"expectedBehaviourConfirmed":false,"simplicityConfirmed":true}}`)
	decoded, err := decodeEngineerReviewDecision(payload)
	if err != nil {
		t.Fatalf("decode final confirmation: %v", err)
	}
	command, ok := decoded.(contracts.DecideReviewOffer)
	if !ok || command.FinalConfirmation == nil {
		t.Fatalf("decoded command has no final confirmation: %#v", decoded)
	}
	if got := *command.FinalConfirmation; got.ArchitectureReviewed != true || got.ExpectedBehaviourConfirmed != false || got.SimplicityConfirmed != true {
		t.Fatalf("decoded final confirmation = %#v", got)
	}
}

func TestDecodeEngineerReviewDecisionRejectsMalformedFinalConfirmation(t *testing.T) {
	for name, confirmation := range map[string]string{
		"partial":    `{"architectureReviewed":true,"expectedBehaviourConfirmed":true}`,
		"unknown":    `{"architectureReviewed":true,"expectedBehaviourConfirmed":true,"simplicityConfirmed":true,"extra":false}`,
		"empty name": `{"architectureReviewed":true,"expectedBehaviourConfirmed":true,"simplicityConfirmed":true,"":false}`,
		"wrong type": `{"architectureReviewed":"true","expectedBehaviourConfirmed":true,"simplicityConfirmed":true}`,
		"null":       `null`,
		"duplicate":  `{"architectureReviewed":true,"expectedBehaviourConfirmed":true,"simplicityConfirmed":true,"simplicityConfirmed":false}`,
	} {
		t.Run(name, func(t *testing.T) {
			payload := json.RawMessage(`{"offerId":"offer-1","draftId":"draft-1","choice":"approve","finalConfirmation":` + confirmation + `}`)
			if _, err := decodeEngineerReviewDecision(payload); err == nil {
				t.Fatal("expected malformed final confirmation to be rejected")
			}
		})
	}
}

func TestDecodeEngineerReviewDecisionRejectsMixedScenarioAndFinalConfirmation(t *testing.T) {
	payload := json.RawMessage(`{"offerId":"offer-1","draftId":"draft-1","choice":"approve","scenarioDecision":{"agreed":true,"reviewedTerms":{"revision":{"stageName":"Needs","revisionKey":"r1","fingerprint":"f1"},"scenario":{"scenarioName":"Initial"},"baseSnapshotId":"base","modelEntry":"model","overlaySnapshotId":"overlay","closureFingerprint":"closure","boundInputs":"inputs","expectedBehaviour":"expected"}},"finalConfirmation":{"architectureReviewed":true,"expectedBehaviourConfirmed":true,"simplicityConfirmed":true}}`)
	if _, err := decodeEngineerReviewDecision(payload); err == nil || !strings.Contains(err.Error(), "invalid engineer.review decision request") {
		t.Fatalf("mixed decision payload error = %v", err)
	}
}

func TestDecodeEngineerReviewDecisionRejectsWithholdFinalConfirmation(t *testing.T) {
	payload := json.RawMessage(`{"offerId":"offer-1","draftId":"draft-1","choice":"withhold","finalConfirmation":{"architectureReviewed":true,"expectedBehaviourConfirmed":true,"simplicityConfirmed":true}}`)
	if _, err := decodeEngineerReviewDecision(payload); err == nil {
		t.Fatal("withhold decision carried a final confirmation")
	}
}

func TestDecodeEngineerReviewDecisionFeedbackKinds(t *testing.T) {
	earliest := "offer-earlier"
	for _, tc := range []struct {
		kind    dc.UC01FeedbackKind
		earlier *string
	}{
		{kind: dc.UC01FeedbackKindClearCorrection},
		{kind: dc.UC01FeedbackKindUnresolvedDecision},
		{kind: dc.UC01FeedbackKindAffectsEarlierApproval, earlier: &earliest},
	} {
		t.Run(string(tc.kind), func(t *testing.T) {
			payload := `{"offerId":"offer-1","draftId":"draft-1","choice":"withhold","feedbackKind":"` + string(tc.kind) + `"`
			if tc.earlier != nil {
				payload += `,"earlierOfferId":"` + *tc.earlier + `"`
			}
			decoded, err := decodeEngineerReviewDecision(json.RawMessage(payload + `}`))
			if err != nil {
				t.Fatalf("decode feedback: %v", err)
			}
			command, ok := decoded.(contracts.DecideReviewOffer)
			if !ok || command.FeedbackKind != tc.kind || !sameOptionalString(command.EarlierOfferId, tc.earlier) {
				t.Fatalf("decoded feedback command = %#v, want kind %q and earlier offer %v", decoded, tc.kind, tc.earlier)
			}
		})
	}
	plain, err := decodeEngineerReviewDecision(json.RawMessage(`{"offerId":"offer-1","draftId":"draft-1","choice":"withhold"}`))
	if err != nil {
		t.Fatalf("plain withhold: %v", err)
	}
	if command := plain.(contracts.DecideReviewOffer); command.FeedbackKind != "" || command.EarlierOfferId != nil {
		t.Fatalf("plain withhold gained feedback: %#v", command)
	}
}

func TestDecodeEngineerReviewDecisionRejectsInvalidFeedback(t *testing.T) {
	base := `{"offerId":"offer-1","draftId":"draft-1","choice":"withhold"`
	scenario := `"scenarioDecision":{"agreed":false,"reviewedTerms":{"revision":{"stageName":"Needs","revisionKey":"r1","fingerprint":"f1"},"scenario":{"scenarioName":"Initial"},"baseSnapshotId":"base","modelEntry":"model","overlaySnapshotId":"overlay","closureFingerprint":"closure","boundInputs":"inputs","expectedBehaviour":"expected"}}`
	for _, tc := range []struct {
		name  string
		field string
	}{
		{"unknown kind", `,"feedbackKind":"other"`},
		{"empty kind", `,"feedbackKind":""`},
		{"wrong kind type", `,"feedbackKind":true`},
		{"null kind", `,"feedbackKind":null`},
		{"duplicate kind", `,"feedbackKind":"clearCorrection","feedbackKind":"unresolvedDecision"`},
		{"unknown earlier offer", `,"earlierOfferID":"offer-earlier"`},
		{"earlier offer only", `,"earlierOfferId":"offer-earlier"`},
		{"affected earlier approval missing id", `,"feedbackKind":"affectsEarlierApproval"`},
		{"affected earlier approval empty id", `,"feedbackKind":"affectsEarlierApproval","earlierOfferId":""`},
		{"affected earlier approval null id", `,"feedbackKind":"affectsEarlierApproval","earlierOfferId":null`},
		{"affected earlier approval wrong id type", `,"feedbackKind":"affectsEarlierApproval","earlierOfferId":3`},
		{"earlier id with correction", `,"feedbackKind":"clearCorrection","earlierOfferId":"offer-earlier"`},
		{"duplicate earlier id", `,"feedbackKind":"affectsEarlierApproval","earlierOfferId":"offer-a","earlierOfferId":"offer-b"`},
		{"scenario mixed with feedback", `,"feedbackKind":"clearCorrection",` + scenario},
		{"final mixed with feedback", `,"feedbackKind":"clearCorrection","finalConfirmation":{"architectureReviewed":true,"expectedBehaviourConfirmed":true,"simplicityConfirmed":true}`},
		{"scenario mixed with earlier offer", `,"earlierOfferId":"offer-earlier",` + scenario},
		{"final mixed with earlier offer", `,"earlierOfferId":"offer-earlier","finalConfirmation":{"architectureReviewed":true,"expectedBehaviourConfirmed":true,"simplicityConfirmed":true}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := decodeEngineerReviewDecision(json.RawMessage(base + tc.field + `}`)); err == nil {
				t.Fatal("invalid feedback decision was accepted")
			}
		})
	}
	t.Run("feedback on approval", func(t *testing.T) {
		payload := json.RawMessage(`{"offerId":"offer-1","draftId":"draft-1","choice":"approve","feedbackKind":"clearCorrection"}`)
		if _, err := decodeEngineerReviewDecision(payload); err == nil {
			t.Fatal("feedback was accepted with an approval")
		}
	})
}

func sameOptionalString(got, want *string) bool {
	if got == nil || want == nil {
		return got == want
	}
	return *got == *want
}
