//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
)

// The activation directory is excluded from project backups. Metadata
// attaches to the Records connection so SQLite commits both images together.
func n1HeadPath(s installation) string { return filepath.Join(filepath.Dir(s.Control), "head.sqlite") }

func n1CleanFiles(s installation, fresh bool) error {
	if err := validateManagedFiles(s, fresh); err != nil {
		return err
	}
	if err := managedFile(n1HeadPath(s), fresh); err != nil {
		return err
	}
	for _, name := range []string{s.Records, s.Journal, s.Control, n1HeadPath(s)} {
		entries, err := os.ReadDir(filepath.Dir(name))
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), filepath.Base(name)+"-") {
				return errInstallation
			}
		}
	}
	return nil
}

func attachN1Head(ctx context.Context, c *sql.Conn, s installation) error {
	if _, err := c.ExecContext(ctx, "ATTACH DATABASE ? AS n1_head", managedURI(n1HeadPath(s))); err != nil {
		return err
	}
	return checkManagedJournal(ctx, c, "n1_head")
}

func n1DesignDigest(ctx context.Context, tx *sql.Tx, s installation, receipt string) (string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT project_id,principal_id,role,record_type,record_key,payload
 FROM main.project_records ORDER BY project_id,principal_id,role,record_type,record_key`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	h := sha256.New()
	part := func(b []byte) {
		h.Write(binary.BigEndian.AppendUint64(nil, uint64(len(b))))
		h.Write(b)
	}
	for _, v := range []string{"syseng/design/head/v1", s.Installation, receipt, s.State.Base.Scope.ProjectId, s.State.Base.Scope.SnapshotId, s.State.Base.ModelEntry} {
		part([]byte(v))
	}
	for rows.Next() {
		var values [6][]byte
		if err = rows.Scan(&values[0], &values[1], &values[2], &values[3], &values[4], &values[5]); err != nil {
			return "", err
		}
		for _, v := range values {
			part(v)
		}
	}
	if err = rows.Err(); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func initN1Head(ctx context.Context, tx *sql.Tx, s installation, receipt string) error {
	sum, err := n1DesignDigest(ctx, tx, s, receipt)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "CREATE TABLE n1_head.design(id INTEGER PRIMARY KEY CHECK(id=1),digest TEXT NOT NULL)"); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO n1_head.design VALUES(1,?)", sum)
	return err
}
