package main

import (
	"database/sql"
	"testing"
)

type approvalFixture struct {
	*testing.T
	tx                  *sql.Tx
	id                  string
	task                taskView
	snap                snapshot
	old, current        string
	rev, tree           string
	marker, key         string
	identity, criterion string
	hold, path          string
}

func newApprovalFixture(t *testing.T) *approvalFixture {
	db, err := sql.Open("sqlite", ":memory:")
	requireSubtaskSuccess(t, err)
	t.Cleanup(func() { db.Close() })
	tx, err := db.Begin()
	requireSubtaskSuccess(t, err)
	t.Cleanup(func() { tx.Rollback() })
	return &approvalFixture{T: t, tx: tx}
}
