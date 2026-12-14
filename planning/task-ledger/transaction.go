// Every command reads a consistent snapshot, including the task details
// returned after a successful write. An immediate writer reserves the lock
// before reading claim state. Concurrent writers can then observe the
// claim or amendment that committed first and apply the appropriate rule.
//
// An execution error leaves the transaction open for deferred rollback.
// A successful result is returned together with the commit error, so the
// caller emits JSON only after SQLite has accepted the commit. This also
// covers failures that appear late, such as contention with a reader.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

func transact(r request) (any, error) {
	// Existing ledgers retain their original read-only command behaviour.
	write := r.writes()
	for {
		dsn, err := databaseURL(r.database, write)
		if err != nil {
			return nil, err
		}
		db, err := sql.Open("sqlite", dsn)
		if err != nil {
			return nil, err
		}
		result, reopen, err := transactOnce(db, r, write)
		db.Close()
		if reopen {
			write = true
			continue
		}
		return result, err
	}
}

func transactOnce(db *sql.DB, r request, write bool) (any, bool, error) {
	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: !write})
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()
	active, err := installed(tx)
	if err != nil {
		return nil, false, err
	}
	if active && !write {
		return nil, true, nil
	}
	if !active && r.command != "audit" && r.command != "reconcile" {
		switch r.command {
		case "session", "delivery", "resume":
			return nil, false, fmt.Errorf("run audit and reconcile before %s", r.command)
		}
		result, err := r.execute(tx)
		if err != nil {
			return nil, false, err
		}
		return result, false, tx.Commit()
	}
	result, err := runManaged(tx, r, active)
	if err != nil || r.command == "audit" {
		return result, false, err
	}
	return result, false, tx.Commit()
}

func runManaged(tx *sql.Tx, r request, active bool) (any, error) {
	root := r.root
	if active {
		if err := tx.QueryRow("SELECT root FROM plan_config WHERE id=1").Scan(&root); err != nil {
			return nil, err
		}
		if r.root != "" {
			input, err := filepath.Abs(r.root)
			if err != nil || input != root {
				return nil, fmt.Errorf("ledger bound to %s", root)
			}
		}
	}
	s, err := capture(root)
	if err != nil {
		return nil, err
	}
	s.Approved, err = approvedFiles(tx, s, r.approvedRoot, active)
	if err != nil {
		return nil, err
	}
	revision, err := ledgerRevision(tx, s)
	if err != nil {
		return nil, err
	}
	if r.command == "reconcile" && revision != r.expect {
		return nil, fmt.Errorf("stale audit revision: run audit again")
	}
	initialMissing := 0
	if !active {
		if exists, err := taskSubtasksTableExists(tx); err != nil {
			return nil, err
		} else if exists {
			err = tx.QueryRow("SELECT count(*) FROM tasks WHERE id NOT IN (SELECT task_id FROM task_subtasks)").Scan(&initialMissing)
			if err != nil {
				return nil, err
			}
		} else if err = tx.QueryRow("SELECT count(*) FROM tasks").Scan(&initialMissing); err != nil {
			return nil, err
		}
		if _, err = applyTaskSubtasks(tx); err != nil {
			return nil, err
		}
		if err = installPlan(tx, root, s.Approved); err != nil {
			return nil, err
		}
	}
	if active && r.approvedRoot != "" {
		data, err := json.Marshal(s.Approved)
		if err != nil {
			return nil, err
		}
		if _, err = tx.Exec("UPDATE plan_config SET approved=? WHERE id=1 AND approved<>?", string(data), string(data)); err != nil {
			return nil, err
		}
	}
	report, err := reconcile(tx, s, revision)
	if err != nil {
		return nil, err
	}
	if !active {
		report.Missing = initialMissing
	}
	var result any = report
	switch r.command {
	case "audit", "reconcile", "session":
	case "delivery":
		result, err = validateDelivery(tx, r, s)
	default:
		if err = guardTransition(tx, r, s); err != nil {
			return nil, err
		}
		result, err = r.execute(tx)
		if err == nil && (r.command == "block" || strings.HasPrefix(r.command, "add-")) {
			_, err = reconcile(tx, s, revision)
		}
	}
	if err != nil {
		return nil, err
	}
	after, err := capture(root)
	if err != nil {
		return nil, err
	}
	after.Approved = s.Approved
	if r.approvedRoot != "" {
		after.Approved, err = approvedFiles(tx, after, r.approvedRoot, active)
		if err != nil {
			return nil, err
		}
	}
	if hashValue(after) != hashValue(s) {
		return nil, fmt.Errorf("planning inputs changed during reconciliation; retry")
	}
	return result, nil
}
