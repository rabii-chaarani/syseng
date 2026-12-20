package projectRecords

import (
	"context"
	"database/sql"
	"errors"
)

// OpenPolicyStore opens the single-connection database pool shared by the
// ProjectRecords owner and its live-policy fence.
func OpenPolicyStore(ctx context.Context, sqlitePath string) (*PolicyStore, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if sqlitePath == "" {
		return nil, errors.New("sqlite path is required")
	}
	dsn, err := policySQLiteURL(sqlitePath)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := initializeProjectRecords(ctx, db); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return &PolicyStore{db: db}, nil
}

func (store *PolicyStore) Close() error {
	if store == nil {
		return nil
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if store.db == nil {
		return nil
	}
	if store.running {
		return errors.New("Project Records policy store is running")
	}
	db := store.db
	store.db, store.authorized, store.live = nil, nil, false
	return db.Close()
}
