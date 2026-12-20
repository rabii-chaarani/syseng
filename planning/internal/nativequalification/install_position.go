// Positions are historical identifiers recorded with prior evidence.
// Allocate the two receipt tasks together after the last occupied batch
// and serial position, leaving the historic rows in place. The caller
// holds the immediate write transaction while reading those maxima and
// inserting the new rows, so there is no intervening writer that can
// reserve the same positions.
//
// The dispatch CLI computes current order from prerequisites. That is
// why the new receipt can receive a late serial position even when it
// must execute before a full verifier that was recorded earlier. The
// visible execution rank reflects that new dependency without rewriting
// evidence references.
//
// During replay the original inserted coordinates are part of the
// amendment identity. Read them from the stored receipt rows instead
// of appending beyond the latest tasks. A later ledger amendment can
// have added unrelated tasks, and a normal claim or completion changes
// execution state while leaving these coordinates intact.
package nativequalification

import (
	"database/sql"
	"fmt"
)

// taskPosition carries the append-only ordering values needed by a receipt row.
type taskPosition struct {
	Batch         int64
	BatchPosition int64
	SerialOrder   int64
}

// placement reuses persisted receipt positions during replay and otherwise
// appends after the current final row in each target batch and global sequence.
func placement(tx *sql.Tx, replay bool) ([]taskPosition, error) {
	if replay {
		return recordedPlacements(tx)
	}
	return appendedPlacements(tx)
}

// recordedPlacements keeps position-bearing task fields immutable after install.
func recordedPlacements(tx *sql.Tx) ([]taskPosition, error) {
	positions := make([]taskPosition, len(Targets))
	for index, target := range Targets {
		row, err := loadTask(tx, target.Receipt)
		if err != nil {
			return nil, err
		}
		positions[index] = taskPosition{Batch: row.Batch, BatchPosition: row.BatchPosition, SerialOrder: row.SerialOrder}
	}
	return positions, nil
}

// appendedPlacements reserves unique positions after all existing tasks while
// respecting the existing per-batch order for targets sharing a batch.
func appendedPlacements(tx *sql.Tx) ([]taskPosition, error) {
	var serial int64
	if err := tx.QueryRow("SELECT COALESCE(max(serial_order),0) FROM tasks").Scan(&serial); err != nil {
		return nil, fmt.Errorf("read task serial position: %w", err)
	}
	positions := make([]taskPosition, len(Targets))
	batchMax := map[int64]int64{}
	for index, target := range Targets {
		row, err := loadTask(tx, target.Full)
		if err != nil {
			return nil, err
		}
		maxPosition, loaded := batchMax[row.Batch]
		if !loaded {
			if err := tx.QueryRow("SELECT COALESCE(max(batch_position),0) FROM tasks WHERE batch=?", row.Batch).Scan(&maxPosition); err != nil {
				return nil, fmt.Errorf("read batch %d position: %w", row.Batch, err)
			}
		}
		serial++
		maxPosition++
		batchMax[row.Batch] = maxPosition
		positions[index] = taskPosition{Batch: row.Batch, BatchPosition: maxPosition, SerialOrder: serial}
	}
	return positions, nil
}
