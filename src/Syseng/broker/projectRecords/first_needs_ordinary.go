package projectRecords

import (
	"context"
	"database/sql"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// A legacy unversioned write cannot establish its predecessor on a managed
// project. Refuse it, including a byte-identical replay of the empty design.
func saveOrdinaryDesign(ctx context.Context, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, project string, design *bc.UC01ReviewLedger) error {
	payload, err := encode(design)
	if err != nil {
		return err
	}
	result, err := db.ExecContext(ctx, `INSERT INTO project_records(project_id,principal_id,role,record_type,record_key,payload)
 SELECT ?,'','','design','current',? WHERE NOT EXISTS(
 SELECT 1 FROM project_records WHERE project_id=? AND record_type IN
 ('uc01-first-state','uc01-first-consumed','uc01-first-settlement','uc01-draft-stage-schedule','design-version'))
 ON CONFLICT(project_id,principal_id,role,record_type,record_key) DO UPDATE SET payload=excluded.payload`, project, payload, project)
	if err != nil {
		return err
	}
	return requireDesignChange(result)
}

func requireDesignChange(result sql.Result) error {
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return errFirstState
	}
	return nil
}
