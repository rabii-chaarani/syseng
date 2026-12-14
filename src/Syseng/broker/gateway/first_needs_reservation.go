package gateway

import (
	"context"
	"encoding/json"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// No insert or upsert: only an independently provisioned row is eligible.
// The protected journal uses its own commit outside the Records transaction.
func (r *firstRun) reserve(ctx context.Context, k bc.UC01FirstNeedsEffectKey) error {
	data, err := json.Marshal(k)
	if err != nil {
		return err
	}
	result, err := r.Journal.ExecContext(ctx, `UPDATE first_needs SET retained=?
 WHERE project=? AND proof=? AND generation=? AND retained IS NULL`, data, k.Caller.ProjectId, k.ProofId, k.ProofRevision)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return errFirstUse
	}
	return nil
}
