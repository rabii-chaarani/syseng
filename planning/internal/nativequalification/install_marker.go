// The native qualification namespace distinguishes a known receipt
// amendment from prior changes to the implementation plan. An empty or
// unexpected marker is treated as an inconsistent ledger rather than
// an invitation to install a new scope.
//
// Changes in task progress leave the marker in place. Compare the marker
// with the freshly reconstructed digest before returning an idempotent
// result. The additions summary counts graph edges that a first install
// actually inserts. An exact replay reports zero additions.
package nativequalification

import (
	"database/sql"
	"fmt"
)

const amendmentNamespace = "amendment.NativeQualification."

// readAmendmentMarker recognizes only this amendment's single namespaced pin;
// another key in the namespace could otherwise make replay identity ambiguous.
func readAmendmentMarker(tx *sql.Tx) (string, bool, error) {
	rows, err := tx.Query("SELECT name,value FROM metadata WHERE substr(name,1,?)=? ORDER BY name", len(amendmentNamespace), amendmentNamespace)
	if err != nil {
		return "", false, fmt.Errorf("read native qualification markers: %w", err)
	}
	defer rows.Close()
	var marker string
	var count int
	for rows.Next() {
		var name, value string
		if err := rows.Scan(&name, &value); err != nil {
			return "", false, fmt.Errorf("read native qualification marker: %w", err)
		}
		count++
		if name != AmendmentKey || count > 1 {
			return "", false, fmt.Errorf("native qualification conflict: unexpected amendment marker %s", name)
		}
		marker = value
	}
	if err := rows.Err(); err != nil {
		return "", false, fmt.Errorf("read native qualification markers: %w", err)
	}
	return marker, count == 1, nil
}

// edgeAdditions counts the copied platform dependencies and each new full-task
// receipt gate so the JSON result describes the transaction's graph changes.
func edgeAdditions(plan installPlan) int {
	count := 0
	for _, target := range plan.Targets {
		count += len(target.CopiedPrerequisites) + 1
	}
	return count
}
