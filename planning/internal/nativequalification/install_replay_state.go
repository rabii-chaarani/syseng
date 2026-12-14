// A completed receipt or verifier on a repeat must still carry a valid
// reviewed proof in the same ledger snapshot. Allow legitimate claims,
// blocks, and completions once their dependencies support them.
// Revalidating stored proof protects the handoff even if its completion
// was recorded by an earlier writer without the full evidence check.
package nativequalification

import (
	"database/sql"
	"fmt"
)

// verifyProgress checks replayed ownership and existing qualification proof.
func verifyProgress(tx *sql.Tx, full, receipt taskRow) error {
	if err := verifyReceiptReadiness(tx, receipt); err != nil {
		return err
	}
	if full.State != "pending" && receipt.State != "completed" {
		return fmt.Errorf("native qualification conflict: %s progressed before its receipt prerequisite completed", full.ID)
	}
	if full.State == "completed" {
		if err := ValidateCompletion(tx, full.ID, full.Detail.String); err != nil {
			return fmt.Errorf("native qualification conflict: %w", err)
		}
	}
	if receipt.State == "completed" {
		if err := ValidateCompletion(tx, receipt.ID, receipt.Detail.String); err != nil {
			return fmt.Errorf("native qualification conflict: %w", err)
		}
	}
	return nil
}
