// The stored task positions deliberately place a consumer before its
// prerequisite. Read the entire plan and the pending projection to show
// that displayed ranks come from the same dependency order. In the live
// queue there is also an unrelated Red. Its earlier stored position
// must not displace the already-eligible Green.
//
// Check the paired task and the two plan pins through show. The sequence
// also distinguishes the old serial position, which must remain available
// to locate evidence captured before the graph changed. A filtered listing
// can omit prerequisite rows but it must preserve their contribution to
// the original execution rank. The pending fixture retains the consumer
// so the test can compare the same row through both commands.

package ledger_test

import (
	"slices"
)

type row struct {
	ID     string `json:"id"`
	Order  int    `json:"execution_order"`
	Serial int    `json:"serial_order"`
}

func ids(rows []row) []string {
	result := make([]string, 0, len(rows))
	for _, row := range rows {
		result = append(result, row.ID)
	}
	return result
}

func checkOrder(f *fixture) {
	rows := decode[[]row](f.t, runFixture(f, "list"))
	a, b := slices.Index(ids(rows), "A.implement"), slices.Index(ids(rows), "B.consumer")
	if a < 0 || b <= a || rows[b].Serial != 1 || rows[b].Order != b+1 {
		f.t.Fatalf("current order must preserve the old serial and follow dependencies: %v", rows)
	}
	pending := decode[[]row](f.t, runFixture(f, "list", "--state", "pending"))
	position := slices.Index(ids(pending), "B.consumer")
	if position < 0 || pending[position] != rows[b] {
		f.t.Fatal("filtering changed current execution rank")
	}
	ready := decode[[]row](f.t, runFixture(f, "ready"))
	if len(ready) == 0 || ready[0].ID != "A.implement" || slices.Contains(ids(ready), "B.consumer") {
		f.t.Fatalf("expected eligible Green first and waiting consumer omitted: %v", ready)
	}
	item := decode[map[string]any](f.t, runFixture(f, "show", "A.implement.red"))
	if item["phase"] != "red" || item["paired_task"] != "A.implement" || item["model_revision"] != modelPin || item["plan_sha256"] != "original-plan" {
		f.t.Fatalf("invalid task context: %v", item)
	}
}
