// The summary owns the fields common to list, ready, and show. Keep the
// persisted task positions and state separate from the execution rank.
// A completed row exposes its evidence and a blocked row exposes its
// reason, using the same detail column and public keys as the legacy CLI.
package main

import "database/sql"

const summaryColumns = `id,label,work_item,batch,batch_position,serial_order,state,agent,updated_at,detail,phase`

type taskSummary struct {
	ID             string   `json:"id"`
	Label          string   `json:"label"`
	WorkItem       string   `json:"work_item"`
	Batch          int      `json:"batch"`
	BatchPosition  int      `json:"batch_position"`
	SerialOrder    int      `json:"serial_order"`
	State          string   `json:"state"`
	Agent          *string  `json:"agent"`
	UpdatedAt      *string  `json:"updated_at"`
	Phase          *string  `json:"phase"`
	Evidence       *string  `json:"evidence,omitempty"`
	Blocker        *string  `json:"blocker,omitempty"`
	ExecutionOrder int      `json:"execution_order,omitempty"`
	Suspended      bool     `json:"suspended,omitempty"`
	Waiting        []string `json:"waiting_for,omitempty"`
	Superseded     bool     `json:"superseded,omitempty"`
	detail         *string
}

func summaryDestinations(t *taskSummary) []any {
	return []any{&t.ID, &t.Label, &t.WorkItem, &t.Batch, &t.BatchPosition, &t.SerialOrder,
		&t.State, &t.Agent, &t.UpdatedAt, &t.detail, &t.Phase}
}

func projectRecordedDetail(t *taskSummary) {
	switch t.State {
	case "completed":
		t.Evidence = t.detail
	case "blocked":
		t.Blocker = t.detail
	}
}

func summaries(tx *sql.Tx) ([]taskSummary, error) {
	return queryRows(tx, func(row scanner) (task taskSummary, err error) {
		err = row.Scan(summaryDestinations(&task)...)
		projectRecordedDetail(&task)
		return task, err
	}, "SELECT "+summaryColumns+" FROM tasks ORDER BY serial_order")
}
