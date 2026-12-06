// Native qualification completion is checked inside the same SQLite
// transaction that writes the state transition. Use the platform task ID
// to select the policy. Existing claim ownership rules continue to govern
// who can complete any task.
//
// Both native steps require reviewed evidence pinned to this model. The
// receipt supplies the build fingerprint and inventory used for the rest
// of qualification. A full verifier cannot settle against a different
// artifact or omit its direct receipt link, even on a ledger opened
// before the amendment was installed. Reports and review references are
// retained with their task evidence for inspection after completion.
package nativequalification

import (
	"database/sql"
	"fmt"
)

type completionEvidence struct {
	Verdict                string `json:"verdict"`
	ModelRevision          string `json:"model_revision"`
	NativeBuildSHA256      string `json:"native_build_sha256"`
	ProfileInventorySHA256 string `json:"profile_inventory_sha256"`
	ReportRef              string `json:"report_ref"`
	ReviewRef              string `json:"review_ref"`
}

// ValidateCompletion leaves unrelated task evidence unchanged. For native
// tasks it requires reviewed pass fields, checks the pinned model, then binds a
// full platform result to the completed direct receipt's build and profile hash.
func ValidateCompletion(tx *sql.Tx, taskID, evidence string) error {
	target, receipt := targetForReceipt(taskID)
	if !receipt {
		var found bool
		target, found = targetForFull(taskID)
		if !found {
			return nil
		}
	}
	if tx == nil {
		return fmt.Errorf("evidence validation requires an active transaction")
	}
	proof, err := reviewedProof(tx, evidence)
	if err != nil {
		return err
	}
	if receipt {
		return nil
	}
	prior, err := readReceiptEvidence(tx, target)
	if err != nil {
		return err
	}
	if proof.NativeBuildSHA256 != prior.NativeBuildSHA256 || proof.ProfileInventorySHA256 != prior.ProfileInventorySHA256 {
		return fmt.Errorf("native evidence build and profile inventory must match the receipt")
	}
	return nil
}
