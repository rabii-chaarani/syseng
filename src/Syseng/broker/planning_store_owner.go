package broker

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

// holdPlanningStoreOwner serializes Planning owners across local broker
// processes. The SQLite write reservation releases when its connection closes.
func holdPlanningStoreOwner(ctx context.Context, sqlitePath string) (func(), error) {
	if sqlitePath == ":memory:" {
		return func() {}, nil
	}
	if strings.HasPrefix(sqlitePath, "file:") {
		return nil, errors.New("governed planning requires a filesystem SQLite path")
	}
	if err := pr.CheckOrdinaryStorePath(sqlitePath); err != nil {
		return nil, err
	}
	path, err := filepath.Abs(sqlitePath)
	if err != nil {
		return nil, err
	}
	resolved, err := filepath.EvalSymlinks(path)
	if errors.Is(err, os.ErrNotExist) {
		var parent string
		parent, err = filepath.EvalSymlinks(filepath.Dir(path))
		resolved = filepath.Join(parent, filepath.Base(path))
	}
	if err != nil {
		return nil, err
	}
	owner := resolved + ".planning-owner"
	if err := pr.CheckOrdinaryStorePath(owner); err != nil {
		return nil, err
	}
	lock, err := sql.Open("sqlite", owner)
	if err != nil {
		return nil, err
	}
	connection, err := lock.Conn(ctx)
	if err != nil {
		lock.Close()
		return nil, err
	}
	if _, err := connection.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		connection.Close()
		lock.Close()
		return nil, fmt.Errorf("reserve the local Planning owner: %w", err)
	}
	return func() {
		connection.ExecContext(context.Background(), "ROLLBACK")
		connection.Close()
		lock.Close()
	}, nil
}
