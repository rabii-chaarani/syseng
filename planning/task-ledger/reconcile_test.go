package main

import (
	"database/sql"
	"strings"
	"testing"
)

func managedCommand(db string, args ...string) (any, error) {
	r, err := parseArgs(append([]string{"--db", db}, args...))
	if err != nil {
		return nil, err
	}
	return transact(r)
}

func mustManage(t *testing.T, path string, args ...string) any {
	t.Helper()
	result, err := managedCommand(path, args...)
	requireSubtaskSuccess(t, err)
	return result
}

func mustReject(t *testing.T, path, message string, args ...string) {
	t.Helper()
	_, err := managedCommand(path, args...)
	if err == nil || !strings.Contains(err.Error(), message) {
		t.Fatalf("%v: expected rejection containing %q, got %v", args, message, err)
	}
}

func execLedgerFixture(t *testing.T, path, statement string, values ...any) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	requireSubtaskSuccess(t, err)
	defer db.Close()
	_, err = db.Exec(statement, values...)
	requireSubtaskSuccess(t, err)
}

func showReconciledTask(t *testing.T, path, task string) taskDetailWithSubtasksView {
	t.Helper()
	return mustManage(t, path, "show", task).(taskDetailWithSubtasksView)
}
