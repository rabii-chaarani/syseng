package projectRecords

import (
	"context"
	"database/sql"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type firstSchedule struct {
	Version  string
	Schedule bc.UC01DraftStageSchedule
}

func commitFirstNeeds(ctx context.Context, tx *sql.Tx, r bc.UC01FirstNeedsSettlement) error {
	k := r.Key
	version := *r.CommittedDesignVersion
	empty := bc.UC01ReviewLedger{LastValidationSequence: -1}
	rows := []struct {
		kind, key string
		value     any
	}{
		{designRecord, "current", empty},
		{"design-version", "current", version},
		{"uc01-draft-stage-schedule", "current", firstSchedule{version, k.Schedule}},
		{"uc01-first-consumed", "current", k},
		{"uc01-first-settlement", k.EffectId, r},
	}
	for _, row := range rows {
		raw, err := encode(row.value)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO project_records(project_id,principal_id,role,record_type,record_key,payload) VALUES(?,'','',?,?,?)", k.Caller.ProjectId, row.kind, row.key, raw)
		if err != nil {
			return err
		}
	}
	return nil
}
