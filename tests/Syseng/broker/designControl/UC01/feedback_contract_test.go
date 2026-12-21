package verification_test

import (
	"encoding/json"
	"testing"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestProtectedFeedbackContract(t *testing.T) {
	var vote api.DecideReviewOffer
	if err := json.Unmarshal([]byte(`{"choice":"withhold","feedbackKind":"affectsEarlierApproval","earlierOfferId":"previous"}`), &vote); err != nil || vote.FeedbackKind != "affectsEarlierApproval" || vote.EarlierOfferId == nil || *vote.EarlierOfferId != "previous" {
		t.Fatal("missing protected feedback", err)
	}
	var receipt api.ReviewReceipt
	if err := json.Unmarshal([]byte(`{"earlierRevision":{"revisionKey":"previous-revision"}}`), &receipt); err != nil || receipt.EarlierRevision == nil || receipt.EarlierRevision.RevisionKey != "previous-revision" || receipt.Offer != nil || receipt.FinalOffer != nil {
		t.Fatal("missing earlier approval identity", err)
	}
}
