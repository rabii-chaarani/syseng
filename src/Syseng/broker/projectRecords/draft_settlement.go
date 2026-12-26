package projectRecords

import (
	"context"
	"database/sql"
	"reflect"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const pendingDraft = "uc01-draft-pending"
const draftInventory = "uc01-draft-inventory"
const draftSource = "uc01-draft-source"

type designRowWriter interface {
	rowQuerier
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

type draftWriteTracker struct {
	tx        *sql.Tx
	attempted bool
}

func (w *draftWriteTracker) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	w.attempted = true
	return w.tx.ExecContext(ctx, query, args...)
}

func (w *draftWriteTracker) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return w.tx.QueryRowContext(ctx, query, args...)
}

type draftSettlement struct {
	Prepared preparedDraft
	Version  string
}

func persistDraft(ctx context.Context, write *draftWriteTracker, p preparedDraft, version string) error {
	tx := write.tx
	project := p.Attempt.Caller.ProjectId
	o := p.Observation
	previous := o.Commit.ExpectedDesignVersion
	if previous == "" || !firstSame(ctx, tx, project, "design-version", previous) {
		return errDraftDenied
	}
	schedule, err := readRecord[firstSchedule](ctx, tx, project, "", "", "uc01-draft-stage-schedule", "current")
	if err != nil || schedule == nil || schedule.Version != previous {
		return errDraftDenied
	}
	ledger, err := readRecord[bc.UC01ReviewLedger](ctx, tx, project, "", "", designRecord, "current")
	if err != nil || ledger == nil || !currentInputs(ledger, schedule.Schedule, o.Draft) {
		return errDraftDenied
	}
	before := *ledger
	if err := replaceAfterDecision(ctx, tx, p, ledger, schedule); err != nil {
		return errDraftDenied
	}
	if p.Effect != nil && !sameScenarioValue(p.Ledger, ledger) {
		return errDraftDenied
	}
	if err := retireSupersededScenarios(ctx, write, project, o.Commit.ExpectedPrevious, o.Reassessment, before, *ledger, schedule.Schedule.EffectiveOrder); err != nil {
		return err
	}
	if o.Inventory != nil {
		i := o.Inventory
		if i.Candidate != o.Work.Candidate || !slices.Equal(i.ReadInputs, o.Commit.Source.ObservedInputs) || len(i.Elements) == 0 {
			return errDraftDenied
		}
		record := designwork.RevisionInventory{Revision: o.Draft.Revision, Verified: *i}
		if err := writeDesignRows(ctx, write, project, []designRow{{draftInventory, record.Revision.StageName, record}}); err != nil {
			return err
		}
	}
	schedule.Version = version
	return writeDesignRows(ctx, write, project, []designRow{
		{designRecord, "current", ledger}, {"design-version", "current", version},
		{"uc01-draft-stage-schedule", "current", schedule},
		{draftSource, o.Draft.Revision.StageName, o.Commit.Source}, {pendingDraft, "current", draftSettlement{p, version}},
	})
}

type designRow struct {
	kind, key string
	value     any
}

func writeDesignRows(ctx context.Context, tx designRowWriter, project string, rows []designRow) error {
	for _, r := range rows {
		b, err := encode(r.value)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO project_records(project_id,principal_id,role,record_type,record_key,payload)
 VALUES(?,'','',?,?,?) ON CONFLICT(project_id,principal_id,role,record_type,record_key)
 DO UPDATE SET payload=excluded.payload`, project, r.kind, r.key, b)
		if err != nil {
			return err
		}
	}
	return nil
}

// Reconcile reads the independently stored source and ledger before clearing
// the durable project fence. A missing or inconsistent row leaves it intact.
func (w DraftWriter) Reconcile(ctx context.Context, a api.AgentAttempt, id string, check firstCheck) (*bc.UC01WorkingDraftSource, error) {
	return w.reconcile(ctx, a, id, check, nil, nil)
}

func (w DraftWriter) reconcile(ctx context.Context, a api.AgentAttempt, id string, check firstCheck, receipt *bc.UC01DraftEffectReceipt, observed *bc.UC01ReviewLedger) (*bc.UC01WorkingDraftSource, error) {
	project := a.Caller.ProjectId
	var source *bc.UC01WorkingDraftSource
	err := w.fence(ctx, a, check, func(tx *sql.Tx) error {
		r, err := readRecord[draftSettlement](ctx, tx, project, "", "", pendingDraft, "current")
		if err != nil || r == nil || !reflect.DeepEqual(r.Prepared.Attempt, a) || !firstSame(ctx, tx, project, "design-version", r.Version) {
			return errDraftDenied
		}
		o := r.Prepared.Observation
		ledger, err := readRecord[bc.UC01ReviewLedger](ctx, tx, project, "", "", designRecord, "current")
		if err != nil || ledger == nil || id != o.Draft.DraftId || !slices.ContainsFunc(ledger.Working, func(d api.UC01Draft) bool { return reflect.DeepEqual(d, o.Draft) }) {
			return errDraftDenied
		}
		source, err = readRecord[bc.UC01WorkingDraftSource](ctx, tx, project, "", "", draftSource, o.Draft.Revision.StageName)
		if err != nil || !reflect.DeepEqual(source, &o.Commit.Source) {
			return errDraftDenied
		}
		if receipt != nil {
			if receipt.CommittedDesignVersion == nil || r.Version != *receipt.CommittedDesignVersion ||
				!sameScenarioValue(receipt, r.Prepared.Effect) || !sameScenarioValue(r.Prepared.Ledger, ledger) {
				return errDraftDenied
			}
			*observed = *ledger
		}
		result, err := tx.ExecContext(ctx, "DELETE FROM project_records WHERE project_id=? AND principal_id='' AND role='' AND record_type=? AND record_key='current'", project, pendingDraft)
		if err != nil {
			return err
		}
		return requireDesignChange(result)
	})
	if err != nil {
		return nil, err
	}
	return source, nil
}

// An owner observation is not a substitute for checking the current
// approved revisions again after taking the writer lock.
func currentInputs(l *bc.UC01ReviewLedger, s bc.UC01DraftStageSchedule, d api.UC01Draft) bool {
	index := slices.Index(s.EffectiveOrder, d.Revision.StageName)
	if index < 0 || index == 0 && len(d.Inputs) != 0 || index > 0 && len(d.Inputs) == 0 {
		return false
	}
	seen := map[string]bool{}
	for _, input := range d.Inputs {
		if seen[input.StageName] || !slices.Contains(s.EffectiveOrder[:index], input.StageName) || slices.Contains(l.Revalidate, input.StageName) {
			return false
		}
		seen[input.StageName] = true
		approved := false
		for _, a := range l.Approved {
			if a.ReviewedOffer.Draft.Revision.StageName == input.StageName {
				if approved || a.ReviewedOffer.Draft.Revision != input || a.ReviewedOffer.OfferId == "" {
					return false
				}
				approved = true
			}
		}
		if !approved {
			return false
		}
	}
	return true
}
