package optionalpins

import (
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestUC07ReviewEvidenceContracts(t *testing.T) {
	const operation brokercontracts.ModelEvidenceOperation = brokercontracts.ModelEvidenceOperationInspectDesignReview
	if operation != "inspectDesignReview" {
		t.Fatalf("review operation = %q", operation)
	}

	var selectionCall brokercontracts.ModelSelectionResolutionCall
	var _ brokercontracts.ModelEvidenceOperation = selectionCall.Operation
	var evidenceCall brokercontracts.ModelEvidenceCall
	var _ brokercontracts.ModelEvidenceOperation = evidenceCall.Operation

	var readFailure brokercontracts.ModelSelectionReadFailure
	var _ brokercontracts.EvidenceScope = readFailure.Scope
	_ = readFailure.Reason
	var resolution brokercontracts.ModelSelectionResolutionResult
	var _ *brokercontracts.ModelSelectionReadFailure = resolution.ReadFailure

	var result brokercontracts.ModelEvidenceResult
	var _ brokercontracts.EvidenceScope = result.Scope
	var _ *brokercontracts.DesignReviewEvidenceReceipt = result.DesignReview
	var receipt brokercontracts.DesignReviewEvidenceReceipt
	_ = receipt.ModelEntry
	var _ brokercontracts.SelectedModelEvidence = receipt.Selected
	var selected brokercontracts.SelectedModelEvidence
	_ = selected.ReadBlocker
	var _ brokercontracts.ReviewMaterial = selected.Resolved
	var _ modelvalue.List[string] = selected.ExpectedDesign
	var _ modelvalue.List[string] = selected.ExpectedLinks

	var review contracts.ReviewDesign
	_ = review.Model
	var reply contracts.DesignReviewReply
	_ = reply.Material
	var _ modelvalue.List[string] = reply.MissingDesign
	var _ modelvalue.List[string] = reply.MissingLinks
	_ = reply.Blocker
}
