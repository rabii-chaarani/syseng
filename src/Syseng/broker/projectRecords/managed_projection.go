package projectRecords

import (
	"context"
	"database/sql"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func readInitialProjection(ctx context.Context, tx *sql.Tx, q bc.UC01FirstNeedsRead, c *bc.UC01FirstNeedsCurrent) (*bc.ProjectRecordsResult, error) {
	if c == nil || !validInitialOrder(c.Schedule) {
		return nil, errFirstState
	}
	d, err := readRecord[bc.UC01ReviewLedger](ctx, tx, c.Key.Caller.ProjectId, "", "", designRecord, "current")
	if err != nil || d == nil {
		return nil, errFirstState
	}
	head := c.Schedule.PendingStages[0]
	read := &bc.UC01DraftReadSet{
		Request: bc.UC01DraftPreparationRead{Exchange: q.Exchange, StageName: head},
		Base:    c.Base, Schedule: &c.Schedule, CurrentStage: head, ApprovedInputs: []api.UC01RevisionBinding{},
		FirstNeedsLineage: &bc.UC01FirstNeedsSourceLineage{OriginalEffectId: c.Key.EffectId, ReservationId: c.Key.ReservationId, DesignVersion: c.DesignVersion, Base: c.Base},
	}
	return &bc.ProjectRecordsResult{Design: d, DesignVersion: &c.DesignVersion, DraftReadSet: read}, nil
}
