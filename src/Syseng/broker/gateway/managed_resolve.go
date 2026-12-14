package gateway

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

func (r *firstRun) readHead(ctx context.Context, reader currentHeadReader) (*bc.ProjectRecordsResult, error) {
	var out *bc.ProjectRecordsResult
	x := freshFirstExchange(r.authority.invocationID)
	err := r.verified(ctx, "inspect", x, func(g FirstUseGrant) error {
		key, err := r.lookup(ctx, g.State)
		if err != nil || key == nil || g.Ordinary || key.AdmittedAttemptId == r.interview.AdmittedAttemptId {
			return errFirstUse
		}
		query := bc.UC01FirstNeedsRead{Key: *key, Exchange: x}
		out, err = reader.ReadInitialHead(ctx, r.authority.attempt, g.State, query, first.Policy(r.checkPolicy))
		return err
	})
	if err != nil || out == nil {
		return nil, errFirstUse
	}
	return out, nil
}
