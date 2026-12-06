// The new row represents verification evidence from the authorized
// platform build. Use the full verifier's work item and the stored UC02
// trace while leaving the original full row available without rewriting it.
package nativequalification

import (
	"encoding/json"
	"fmt"
)

// planReceipt defines the platform's new verification row from reviewed inputs.
func planReceipt(full taskRow, target Target, selection uc02Selection, position taskPosition) (plannedTask, error) {
	modelElements, err := receiptModelElements(full, selection.ModelElements)
	if err != nil {
		return plannedTask{}, err
	}
	receipt := plannedTask{
		ID: target.Receipt, Label: "Verify " + target.Name + " UC02 save receipts",
		WorkItem: full.WorkItem, Batch: position.Batch,
		BatchPosition: position.BatchPosition, SerialOrder: position.SerialOrder,
		Outcome: ReceiptOutcome, ModelElements: modelElements,
		VerificationCases: string(selection.Cases), VerificationTests: string(selection.Tests), Phase: "verification",
	}
	return receipt, nil
}

// receiptModelElements merges the existing deployment references with UC02's
// owning model elements while retaining their original order.
func receiptModelElements(full taskRow, useCaseElements []string) (string, error) {
	platformElements, err := stringList(full.ModelElements, full.ID+" model elements")
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(unique(append(platformElements, useCaseElements...)))
	if err != nil {
		return "", fmt.Errorf("encode model references for %s: %w", full.ID, err)
	}
	return string(encoded), nil
}
