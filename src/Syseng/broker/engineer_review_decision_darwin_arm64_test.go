//go:build darwin && arm64

package broker

import (
	"encoding/json"
	"strings"
	"testing"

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
