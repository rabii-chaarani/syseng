package projectRecords

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const correctionRecord = "uc01-protected-correction"

// Retain only an enrolled decision made under this exact policy. Neither
// schedule membership nor a proposal from the agent is a reopening.
func protectedChange(version string, authority bc.UC01DraftPolicyIdentity, raw []byte) (*designwork.Correction, error) {
	var state struct {
		EarlierRevision                      *api.UC01RevisionBinding
		Reviewer                             api.AuthenticatedCaller
		Reopened                             *api.UC01RevisionBinding
		Withheld, Consumed, AwaitingFeedback bool
		Presented                            *api.UC01ApprovalOffer
	}
	if err := json.Unmarshal(raw, &state); err != nil {
		return nil, err
	}
	if state.Reviewer.ProjectId != authority.ProjectId || state.Reviewer.PrincipalId != authority.EngineerPrincipalId || state.Reviewer.Role != api.CallerRoleEngineer {
		return nil, errDraftDenied
	}
	target := state.Reopened
	if target == nil && state.Withheld && state.Consumed && state.Presented != nil {
		target = &state.Presented.Draft.Revision
	}
	if target == nil {
		return nil, nil
	}
	return &designwork.Correction{Version: version, Authority: authority, Target: *target, Decision: raw, AwaitingFeedback: state.AwaitingFeedback, EarlierDecision: state.EarlierRevision != nil}, nil
}

func currentCorrection(ctx context.Context, tx *sql.Tx, project, version string) (*designwork.Correction, error) {
	c, err := readRecord[designwork.Correction](ctx, tx, project, "", "", correctionRecord, "current")
	if err != nil || c == nil || c.Version != version {
		return nil, err
	}
	if c.AwaitingFeedback {
		return c, errDraftDenied
	}
	return c, nil
}

func replaceAfterDecision(ctx context.Context, tx *sql.Tx, p preparedDraft, l *bc.UC01ReviewLedger, s *firstSchedule) error {
	o := p.Observation
	c, err := currentCorrection(ctx, tx, p.Attempt.Caller.ProjectId, s.Version)
	if err != nil {
		return err
	}
	if c == nil {
		if o.Correction != nil || len(s.Schedule.PendingStages) == 0 || s.Schedule.PendingStages[0] != o.Draft.Revision.StageName {
			return errDraftDenied
		}
		next, ok := designwork.WorkingSuccessor(*l, o)
		if !ok {
			return errDraftDenied
		}
		*l = next
		return nil
	}
	if c.Authority != p.Authority || !reflect.DeepEqual(c, o.Correction) || o.Commit.ExpectedPrevious == nil || *o.Commit.ExpectedPrevious != c.Target || o.Draft.Revision.StageName != c.Target.StageName || c.Target.Fingerprint == o.Draft.Revision.Fingerprint {
		return errDraftDenied
	}
	if !slices.ContainsFunc(l.Working, func(d api.UC01Draft) bool { return d.Revision == c.Target }) || o.Reassessed == nil || !slices.ContainsFunc(o.Reassessed.Working, func(d api.UC01Draft) bool { return reflect.DeepEqual(d, o.Draft) }) {
		return errDraftDenied
	}
	*l = *o.Reassessed
	s.Schedule.PendingStages = o.Pending
	return nil
}
