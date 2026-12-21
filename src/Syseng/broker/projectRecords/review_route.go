package projectRecords

import (
	"context"
	"database/sql"
	"strings"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// FinalReviewRoute reads the current project schedule for offer reads and the
// durable project-scoped reservation for final decisions. A reserved ID stays
// on the final lane after withholding and upstream reopening.
func (w DraftWriter) FinalReviewRoute(ctx context.Context, caller api.AuthenticatedCaller, command api.ReviewCommand) (bool, error) {
	if ctx == nil || w.Store == nil || caller.Role != api.CallerRoleEngineer ||
		!validDraftIdentity(caller.PrincipalId) || caller.ProjectId != w.Anchor.Project {
		return false, errDraftDenied
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	s := w.Store
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil || !s.live {
		return false, errDraftDenied
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	switch request := command.(type) {
	case api.ReadReviewOffer:
		schedule, err := readRecord[firstSchedule](ctx, tx, caller.ProjectId, "", "", "uc01-draft-stage-schedule", "current")
		if err != nil || schedule == nil || !validReviewRouteSchedule(*schedule) ||
			!firstSame(ctx, tx, caller.ProjectId, "design-version", schedule.Version) {
			return false, errDraftDenied
		}
		return request.StageName == schedule.Schedule.FinalStage, nil
	case api.DecideReviewOffer:
		if strings.TrimSpace(request.OfferId) == "" {
			return false, nil
		}
		binding, err := readRecord[finalReviewAttemptBinding](ctx, tx, caller.ProjectId, "", "", finalReviewAttemptRecord, request.OfferId)
		if err != nil {
			return false, errDraftDenied
		}
		if binding == nil {
			return false, nil
		}
		if binding.OfferID != request.OfferId || binding.Version == "" || binding.Head.Version != binding.Version ||
			binding.Caller.ProjectId != caller.ProjectId || binding.Caller.Role != api.CallerRoleEngineer ||
			!validDraftIdentity(binding.Caller.PrincipalId) || binding.Authority.ProjectId != caller.ProjectId {
			return false, errDraftDenied
		}
		return true, nil
	default:
		return false, nil
	}
}

func validReviewRouteSchedule(saved firstSchedule) bool {
	if strings.TrimSpace(saved.Version) == "" || len(saved.Schedule.EffectiveOrder) == 0 ||
		saved.Schedule.FinalStage == "" || saved.Schedule.EffectiveOrder[len(saved.Schedule.EffectiveOrder)-1] != saved.Schedule.FinalStage {
		return false
	}
	positions := make(map[string]int, len(saved.Schedule.EffectiveOrder))
	for index, stage := range saved.Schedule.EffectiveOrder {
		if strings.TrimSpace(stage) == "" || positions[stage] != 0 {
			return false
		}
		positions[stage] = index + 1
	}
	last := 0
	for _, entry := range saved.Schedule.PendingStages {
		position := positions[entry]
		if position == 0 || position <= last || entry == saved.Schedule.FinalStage {
			return false
		}
		last = position
	}
	return true
}
