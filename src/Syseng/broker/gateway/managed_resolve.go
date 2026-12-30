package gateway

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func (r *firstRun) readHead(ctx context.Context, reader currentHeadReader) (*bc.ProjectRecordsResult, error) {
	var out *bc.ProjectRecordsResult
	err := r.withInitialHead(ctx, reader, func(head *bc.ProjectRecordsResult) error {
		out = head
		return nil
	})
	return out, err
}

// Keep the same activation lease through any work that consumes this head.
func (r *firstRun) withInitialHead(ctx context.Context, reader currentHeadReader, use func(*bc.ProjectRecordsResult) error) error {
	x := freshFirstExchange(r.authority.invocationID)
	return r.verified(ctx, "inspect", x, func(g FirstUseGrant) error {
		if r.authority.draft && !observationwire.MatchesSession(g.Session.Dispatch.Enrollment.SessionId, r.interview.AdmittedAttemptId) {
			return errFirstUse
		}
		key, err := r.lookup(ctx, g.State)
		if err != nil || key == nil || g.Ordinary || key.AdmittedAttemptId == r.interview.AdmittedAttemptId {
			return errFirstUse
		}
		query := bc.UC01FirstNeedsRead{Key: *key, Exchange: x}
		out, err := reader.ReadInitialHead(ctx, r.authority.attempt, g.State, query, first.Policy(r.checkPolicy))
		if err != nil || out == nil {
			return errFirstUse
		}
		return use(out)
	})
}
