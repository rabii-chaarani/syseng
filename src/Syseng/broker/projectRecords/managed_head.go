package projectRecords

import (
	"context"
	"database/sql"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ReadInitialHead is a separate, freshly authorized read. It does not
// reuse the first writer's result or accept an agent-selected stage.
func (s *PolicyStore) ReadInitialHead(ctx context.Context, a api.AgentAttempt, state firstState, q bc.UC01FirstNeedsRead, check firstCheck) (*bc.ProjectRecordsResult, error) {
	if a.Caller != q.Key.Caller || q.Exchange.InvocationId == q.Key.Exchange.InvocationId || q.Exchange.RequestId == "" {
		return nil, errFirstState
	}
	var out *bc.ProjectRecordsResult
	err := s.firstFence(ctx, a, check, func(tx *sql.Tx) error {
		r, err := readRecord[bc.UC01FirstNeedsSettlement](ctx, tx, a.Caller.ProjectId, "", "", "uc01-first-settlement", q.Key.EffectId)
		if err != nil || r == nil || !reflect.DeepEqual(r.Key, q.Key) {
			return errFirstState
		}
		current := currentFirstNeeds(ctx, tx, state, r)
		out, err = readInitialProjection(ctx, tx, q, current)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
