package projectRecords

import (
	"context"
	"database/sql"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (s *PolicyStore) ReadFirstNeeds(ctx context.Context, a api.AgentAttempt, state firstState, query bc.UC01FirstNeedsRead, check firstCheck) (*bc.UC01FirstNeedsReadback, error) {
	key := query.Key
	if key.Caller != a.Caller || query.Exchange.RequestId == "" || query.Exchange == key.Exchange {
		return nil, errFirstState
	}
	result := &bc.UC01FirstNeedsReadback{Query: query}
	err := s.firstFence(ctx, a, check, func(tx *sql.Tx) error {
		r, err := readRecord[bc.UC01FirstNeedsSettlement](ctx, tx, a.Caller.ProjectId, "", "", "uc01-first-settlement", key.EffectId)
		if err != nil || r == nil || !reflect.DeepEqual(r.Key, key) {
			// Policy was established, but the original settlement was not.
			return nil
		}
		result.Original = r
		result.Current = currentFirstNeeds(ctx, tx, state, r)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if result.Original == nil {
		return nil, nil
	}
	return result, nil
}
