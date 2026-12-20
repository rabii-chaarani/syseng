package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

// Delivery covers the immutable candidate, including its model. The checked
// out working tree can belong to a completely different in-flight task.
func verifyDeliveryModel(root string, r request, proof proofHeader) error {
	if !approvedBase(root, r.base) {
		return fmt.Errorf("base must match a fetched approved branch tip")
	}
	return verifyCommitModel(root, r.head, proof.Model.SHA256)
}

func verifyCommitModel(root, rev, model string) error {
	manifest, err := exec.Command("git", "-C", root, "show", rev+":.opensysml-go.json").Output()
	if err != nil {
		return fmt.Errorf("missing candidate model manifest: %w", err)
	}
	var pin struct{ Model string }
	if err = json.Unmarshal(manifest, &pin); err != nil || pin.Model != model {
		return fmt.Errorf("candidate manifest differs from the approved model")
	}
	data, err := exec.Command("git", "-C", root, "archive", "--format=tar", rev, "model").Output()
	if err != nil {
		return err
	}
	return checkArchive(data, model)
}
