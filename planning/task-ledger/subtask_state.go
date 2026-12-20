package main

import (
	"database/sql"
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/tasksubtasks"
)

// taskSubtaskState keeps the source snapshot, existing raw bytes, and generated
// definitions together so validation and insertion use one transaction view.
type taskSubtaskState struct {
	// Pins are digest inputs; marker metadata stores their combined hash only.
	Pins         map[string]string
	StoredDigest string
	// Table and marker presence must move together after the first installation.
	Marked, TableExists bool
	// Entries preserve raw database bytes; definitions are regenerated from current source rows.
	Entries       []taskSubtasksEntry
	Sources       []tasksubtasks.Source
	Groups        map[string][]tasksubtasks.Step
	Definitions   map[string]string
	TotalSubtasks int
}

// readTaskSubtaskState snapshots pins, task scopes, and installed raw groups
// before the caller makes any additive change.
func readTaskSubtaskState(tx *sql.Tx) (taskSubtaskState, error) {
	// The writer transaction keeps pins, amendment state, and task rows in one snapshot.
	meta, err := metadata(tx)
	if err != nil {
		return taskSubtaskState{}, err
	}
	// Approval pins come from metadata, not from whichever checkout runs the command.
	state := taskSubtaskState{Pins: taskSubtaskPins(meta)}
	if state.Pins["model_revision"] == "" || state.Pins["plan_sha256"] == "" {
		// Empty pins cannot bind this amendment to an approved plan or future retry.
		return taskSubtaskState{}, fmt.Errorf("task subtasks require recorded model_revision and plan_sha256 pins")
	}
	if err := readTaskSubtaskGroups(tx, meta, &state); err != nil {
		return taskSubtaskState{}, err
	}
	// Keep sources and stored groups in one transaction view so no writer can interleave them.
	if err := readTaskSubtaskScope(tx, &state); err != nil {
		return taskSubtaskState{}, err
	}
	return state, nil
}

// readTaskSubtaskGroups rejects an unmarked extension table and a marker whose
// table vanished; both states would make a safe append ambiguous.
func readTaskSubtaskGroups(tx *sql.Tx, meta map[string]string, state *taskSubtaskState) error {
	// The marker authenticates exact stored group text; table state alone is not enough.
	state.StoredDigest, state.Marked = meta[taskSubtasksKey]
	// Presence is distinct from value: an empty marker is a corrupt installation, not a fresh one.
	var err error
	state.TableExists, err = taskSubtasksTableExists(tx)
	if err != nil {
		return err
	}
	if state.Marked && !state.TableExists {
		// A dangling digest cannot prove which groups were previously accepted.
		return fmt.Errorf("task subtasks conflict: amendment marker exists but task_subtasks is missing")
	}
	if !state.Marked && state.TableExists {
		// Unknown groups must not be mistaken for an empty first installation.
		return fmt.Errorf("task subtasks conflict: task_subtasks exists without an amendment marker")
	}
	if state.TableExists {
		// Keep definitions as strings so integrity checks see every persisted byte.
		// Reading the complete set detects deletions that a single-parent lookup would miss.
		state.Entries, err = readTaskSubtasksEntries(tx)
		if err != nil {
			return err
		}
	}
	// Marker syntax and its digest are checked after the full raw group set is available.
	return nil
}

// readTaskSubtaskScope derives every parent definition before writes, including
// current tasks that have not yet received an installed group.
func readTaskSubtaskScope(tx *sql.Tx, state *taskSubtaskState) error {
	// Rebuild from recorded scope, not mutable task progress or the current checkout.
	// Parent state, claims, and completion evidence are intentionally outside the generator input.
	// This keeps an accepted breakdown stable while a task moves through the ledger lifecycle.
	var err error
	state.Sources, err = taskSubtaskSources(tx)
	if err != nil {
		return err
	}
	// Serial order makes source generation and new-parent reporting reproducible.
	state.Groups, state.Definitions, state.TotalSubtasks, err = generateTaskSubtaskDefinitions(state.Sources)
	// Reuse these canonical encodings for both replay comparison and insertion.
	// No generated group is written until the entire source set has passed validation.
	return err
}
