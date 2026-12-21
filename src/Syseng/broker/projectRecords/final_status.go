package projectRecords

import (
	"context"
	"database/sql"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// FinalStatus exposes only the safe workflow outcome. Completion is visible to
// the agent only while the current policy and exact assembled version still
// match an approved terminal checkpoint.
func (w DraftWriter) FinalStatus(ctx context.Context, attempt api.AgentAttempt, check firstCheck) (api.UC01Outcome, error) {
	outcome := api.UC01OutcomeQuestion
	err := w.fence(ctx, attempt, check, func(tx *sql.Tx) error {
		head, err := w.assemblyHead(ctx, tx)
		if err != nil {
			return nil
		}
		if len(head.Sources) == 0 {
			return nil
		}
		authority, _, err := currentDraftRules(ctx, tx, w.Path, w.Anchor, bc.UC01AffectedDraft{
			Candidate: bc.UC01DraftCandidate{Base: head.Sources[0].Base},
		})
		if err != nil || authority.ProjectId != attempt.Caller.ProjectId {
			return nil
		}
		pointer, err := readRecord[finalReviewPointer](ctx, tx, attempt.Caller.ProjectId, "", "", finalReviewCurrentRecord, "current")
		if err != nil || pointer == nil || pointer.Version != head.Version || !pointer.Settled || !sameCaller(pointer.Caller, api.AuthenticatedCaller{
			ProjectId: attempt.Caller.ProjectId, PrincipalId: authority.EngineerPrincipalId, Role: api.CallerRoleEngineer,
		}) {
			return err
		}
		checkpoint, err := readRecord[finalReviewCheckpoint](ctx, tx, attempt.Caller.ProjectId, "", "", finalReviewCheckpointRecord, pointer.OfferID)
		if err != nil || checkpoint == nil {
			return err
		}
		if checkpoint.OfferID == pointer.OfferID && checkpoint.Version == head.Version && checkpoint.Settled &&
			checkpoint.Approved && !checkpoint.Withheld && sameCaller(checkpoint.Caller, pointer.Caller) &&
			checkpoint.Authority == authority && reflect.DeepEqual(checkpoint.Head, head) &&
			pointer.Approved && !pointer.Withheld {
			outcome = api.UC01OutcomeComplete
		}
		return nil
	})
	if err != nil {
		return api.UC01OutcomeUnavailable, err
	}
	return outcome, nil
}
