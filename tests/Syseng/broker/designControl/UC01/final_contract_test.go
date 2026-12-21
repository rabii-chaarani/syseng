package verification_test

import (
	"encoding/json"
	"testing"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestProtectedFinalContract(t *testing.T) {
	var command api.DecideReviewOffer
	err := json.Unmarshal([]byte(`{"finalConfirmation":{"architectureReviewed":true,"expectedBehaviourConfirmed":false,"simplicityConfirmed":true}}`), &command)
	c := command.FinalConfirmation
	if err != nil || c == nil || !c.ArchitectureReviewed || c.ExpectedBehaviourConfirmed || !c.SimplicityConfirmed {
		t.Fatal("lost explicit confirmation fields", err)
	}
	var receipt api.ReviewReceipt
	if err := json.Unmarshal([]byte(`{"finalOffer":{"approvalOffer":{"offerId":"validation-attempt"}}}`), &receipt); err != nil || receipt.FinalOffer == nil || receipt.FinalOffer.ApprovalOffer.OfferId != "validation-attempt" || receipt.Offer != nil {
		t.Fatal("lost protected final offer", err)
	}
}
