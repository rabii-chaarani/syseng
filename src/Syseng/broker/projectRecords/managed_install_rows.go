//go:build darwin && arm64

package projectRecords

import (
	"context"
	"database/sql"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

func installFirstRows(ctx context.Context, c *sql.Conn, s first.InstallSpec, issuer string) error {
	return initializeFirstRows(ctx, c, s, issuer, nil)
}
func initializeFirstRows(ctx context.Context, c *sql.Conn, s first.InstallSpec, issuer string, finish func(*sql.Tx) error) error {
	tx, err := c.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = stageFirstRows(ctx, tx, s, issuer); err != nil {
		return err
	}
	if finish != nil {
		if err := finish(tx); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func stageFirstRows(ctx context.Context, tx *sql.Tx, s first.InstallSpec, issuer string) error {
	raw, err := encode(s.State)
	if err != nil {
		return err
	}
	project := s.Caller.ProjectId
	for _, step := range []struct {
		sql  string
		args []any
	}{
		{`CREATE TABLE main.project_records(project_id TEXT NOT NULL,principal_id TEXT NOT NULL,role TEXT NOT NULL,record_type TEXT NOT NULL,record_key TEXT NOT NULL,payload BLOB NOT NULL,PRIMARY KEY(project_id,principal_id,role,record_type,record_key))`, nil},
		{`INSERT INTO main.project_records VALUES(?,'','','uc01-first-state','current',?)`, []any{project, raw}},
		{`CREATE TABLE reservation.first_needs(project TEXT PRIMARY KEY,proof TEXT NOT NULL,generation TEXT NOT NULL,retained BLOB)`, nil},
		{`INSERT INTO reservation.first_needs VALUES(?,?,?,NULL)`, []any{project, s.State.ProofID, s.State.ProofRevision}},
		{`CREATE TABLE controller.activation(project TEXT PRIMARY KEY,manifest TEXT NOT NULL,revoked INTEGER NOT NULL DEFAULT 0,spent TEXT,receipt TEXT)`, nil},
		{`CREATE TABLE controller.observed(id TEXT PRIMARY KEY)`, nil},
		{`INSERT INTO controller.activation(project,manifest) VALUES(?,?)`, []any{project, first.Digest(s.Bytes())}},
	} {
		if _, err = tx.ExecContext(ctx, step.sql, step.args...); err != nil {
			return err
		}
	}
	if err = first.PinInstallation(ctx, tx, issuer, s); err != nil {
		return err
	}
	return initializeCurrentAttemptPolicy(ctx, tx, managedPolicy(s))
}
