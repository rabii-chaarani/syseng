package firstneeds

import (
	"context"
	"database/sql"
	_ "modernc.org/sqlite"
	"path/filepath"
	"testing"
	"time"
)

func TestCanceledReadLeaseSurvivesUntilReleaseReturns(t *testing.T) {
	for _, purpose := range []string{"inspect", "engineer"} {
		t.Run(purpose, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "control.sqlite")
			open := func() *sql.DB {
				db, err := sql.Open("sqlite", path+"?_txlock=immediate&_pragma=busy_timeout(20)")
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { db.Close() })
				return db
			}
			var s InstallSpec
			s.Caller.ProjectId = "project"
			first, other := open(), open()
			c := Controller{spec: s, control: first, journal: other}
			for _, q := range []string{"CREATE TABLE activation(project,manifest,spent,receipt,revoked)", "CREATE TABLE first_needs(project,proof,generation,retained)", "INSERT INTO first_needs VALUES('project','','',NULL)"} {
				if _, err := first.Exec(q); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := first.Exec("INSERT INTO activation VALUES('project',?,NULL,NULL,0)", Digest(s.Bytes())); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			use := func() error {
				cancel()
				for range 3 {
					tx, err := other.BeginTx(t.Context(), nil)
					if err == nil {
						tx.Rollback()
						t.Fatal("independent activation changed before reply callback returned")
					}
					if e, ok := err.(interface{ Code() int }); !ok || e.Code() != 5 {
						t.Fatal(err)
					}
					time.Sleep(time.Millisecond)
				}
				return ctx.Err()
			}
			var err error
			if purpose == "inspect" {
				err = c.withLease(ctx, Request{Purpose: purpose}, Grant{}, func(Grant) error { return use() })
			} else {
				err = c.WithActive(ctx, use)
			}
			if err != context.Canceled {
				t.Fatalf("cancellation lost: %v", err)
			}
			tx, err := other.BeginTx(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			tx.Rollback()
		})
	}
}
