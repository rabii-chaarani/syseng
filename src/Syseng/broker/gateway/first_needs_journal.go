package gateway

import (
	"context"
	"encoding/json"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (r *firstRun) lookup(ctx context.Context, state FirstUseState) (*bc.UC01FirstNeedsEffectKey, error) {
	var data []byte
	err := r.Journal.QueryRowContext(ctx, `SELECT retained FROM first_needs WHERE project=? AND proof=? AND generation=?`,
		state.Base.Scope.ProjectId, state.ProofID, state.ProofRevision).Scan(&data)
	if err != nil || data == nil {
		return nil, err
	}
	var key bc.UC01FirstNeedsEffectKey
	if json.Unmarshal(data, &key) != nil || key.Caller != r.interview.Caller || key.EffectId == "" || key.ProofId != state.ProofID || key.ProofRevision != state.ProofRevision || key.ReservationId == "" {
		return nil, errFirstUse
	}
	return &key, nil
}
