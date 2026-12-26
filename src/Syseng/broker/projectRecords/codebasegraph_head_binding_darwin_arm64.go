//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
)

type n1FileSet map[string]os.FileInfo

func pinN1Files(s installation) (n1FileSet, error) {
	pins := n1FileSet{}
	for _, path := range []string{s.Records, s.Journal, s.Control, n1HeadPath(s)} {
		info, err := os.Lstat(path)
		if err != nil || privatePath(path, false) != nil || info.Mode().Perm() != 0600 {
			return nil, errInstallation
		}
		pins[path] = info
	}
	return pins, nil
}

func (p n1FileSet) current() bool {
	for name, want := range p {
		info, err := os.Lstat(name)
		if err != nil || !os.SameFile(info, want) || info.Mode() != want.Mode() || privatePath(name, false) != nil {
			return false
		}
	}
	return true
}

func checkN1Schema(ctx context.Context, tx *sql.Tx, schema, path string) error {
	var attached, mode string
	var sync int
	if err := tx.QueryRowContext(ctx, "SELECT file FROM pragma_database_list WHERE name=?", schema).Scan(&attached); err != nil {
		return errInstallation
	}
	expected, err := filepath.EvalSymlinks(path)
	if err != nil || attached != expected {
		return errInstallation
	}
	if err = tx.QueryRowContext(ctx, "PRAGMA "+schema+".journal_mode").Scan(&mode); err != nil || mode != "delete" {
		return errInstallation
	}
	if err = tx.QueryRowContext(ctx, "PRAGMA "+schema+".synchronous").Scan(&sync); err != nil || sync != 3 {
		return errInstallation
	}
	return nil
}

func (s *N1Stores) bindHead(ctx context.Context, o *N1Opened, pins n1FileSet) error {
	conn, err := o.policy.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	spec := s.spec
	if err = attachN1Head(ctx, conn, spec); err != nil {
		return err
	}
	receipt := s.candidate.Anchor.TransitionDigest
	o.policy.head = func(ctx context.Context, tx *sql.Tx, advance bool) error {
		if !pins.current() || checkN1Schema(ctx, tx, "main", spec.Records) != nil || checkN1Schema(ctx, tx, "n1_head", n1HeadPath(spec)) != nil {
			return errInstallation
		}
		sum, e := n1DesignDigest(ctx, tx, spec, receipt)
		if e != nil {
			return e
		}
		var current string
		if e = tx.QueryRowContext(ctx, "SELECT digest FROM n1_head.design WHERE id=1").Scan(&current); e != nil {
			return e
		}
		if sum == current {
			return nil
		}
		if !advance {
			return errInstallation
		}
		result, e := tx.ExecContext(ctx, "UPDATE n1_head.design SET digest=? WHERE id=1 AND digest=?", sum, current)
		if e != nil {
			return e
		}
		return requireDesignChange(result)
	}
	return nil
}
