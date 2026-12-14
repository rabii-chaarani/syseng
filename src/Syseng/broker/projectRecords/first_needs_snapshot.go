package projectRecords

import (
	"context"
	"database/sql"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sameFirstRecords(ctx context.Context, tx *sql.Tx, state firstState, k bc.UC01FirstNeedsEffectKey, version string) bool {
	p := k.Caller.ProjectId
	var count int
	err := tx.QueryRowContext(ctx, `SELECT count(*) FROM project_records WHERE project_id=?
 AND record_type NOT IN ('attempt-policy-current','attempt-policy-initialized')`, p).Scan(&count)
	return err == nil && count == 6 && firstSame(ctx, tx, p, "uc01-first-state", state) &&
		firstSame(ctx, tx, p, designRecord, bc.UC01ReviewLedger{LastValidationSequence: -1}) &&
		firstSame(ctx, tx, p, "design-version", version) &&
		firstSame(ctx, tx, p, "uc01-draft-stage-schedule", firstSchedule{version, k.Schedule}) &&
		firstSame(ctx, tx, p, "uc01-first-consumed", k)
}

func firstSame[T any](ctx context.Context, tx *sql.Tx, project, kind string, want T) bool {
	got, err := readRecord[T](ctx, tx, project, "", "", kind, "current")
	return err == nil && got != nil && reflect.DeepEqual(*got, want)
}
