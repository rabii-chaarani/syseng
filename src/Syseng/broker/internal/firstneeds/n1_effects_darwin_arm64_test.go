//go:build syseng_codebasegraph && cgo

package firstneeds

import (
	"context"
	"database/sql"
	_ "modernc.org/sqlite"
	"path/filepath"
	"testing"
)

func n1EffectFixture(t *testing.T) *Controller {
	t.Helper()
	db, e := sql.Open("sqlite", filepath.Join(t.TempDir(), "state.sqlite")+"?_txlock=immediate")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	var s InstallSpec
	s.Caller.ProjectId = "codebaseGraph"
	for _, q := range []string{"CREATE TABLE activation(project,manifest,spent,receipt,revoked)", "CREATE TABLE first_needs(project,proof,generation,retained)", "CREATE TABLE observed(id TEXT PRIMARY KEY)", "INSERT INTO first_needs VALUES('codebaseGraph','','',NULL)"} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec("INSERT INTO activation VALUES('codebaseGraph',?,NULL,NULL,0)", Digest(s.Bytes())); err != nil {
		t.Fatal(err)
	}
	return &Controller{spec: s, control: db, journal: db}
}

func TestN1EffectContinuity(t *testing.T) {
	c := n1EffectFixture(t)
	held, revoked := false, false
	c.acquire = func(ctx context.Context) (func(), error) {
		if revoked || held || ctx.Err() != nil {
			return nil, ErrUnverified
		}
		held = true
		return func() { held = false }, nil
	}
	for _, purpose := range []string{"inspect", "review", "preflight", "create", "recover"} {
		revoked = false
		entered := false
		use := func(Grant) error {
			entered = true
			if !held {
				t.Fatal("outside authority lease", purpose)
			}
			return nil
		}
		if err := c.withLease(t.Context(), Request{Purpose: purpose}, Grant{}, use); err != nil || !entered || held {
			t.Fatal("live effect", purpose, err)
		}
		entered = false
		revoked = true
		if c.withLease(t.Context(), Request{Purpose: purpose}, Grant{}, use) == nil || entered || held {
			t.Fatal("revoked effect entered", purpose)
		}
	}
	if c.claimAttempt(t.Context(), Request{}) == nil {
		t.Fatal("admission wrote after revocation")
	}
	var n int
	if err := c.control.QueryRow("SELECT count(*) FROM observed").Scan(&n); err != nil || n != 0 {
		t.Fatal("unexpected admission state")
	}
}

func TestN1NoUnspentRenewal(t *testing.T) {
	c := n1EffectFixture(t)
	c.acquire = func(context.Context) (func(), error) { return func() {}, nil }
	c.spec.Roles[0].Public = []byte("one")
	c.spec.Roles[1].Public = []byte("two")
	root := []byte("authority")
	if _, err := c.control.Exec("UPDATE activation SET manifest=?", Digest(c.spec.Bytes())); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"installer:" + Digest(root), "role:" + Digest(c.spec.Roles[0].Public), "role:" + Digest(c.spec.Roles[1].Public)} {
		if _, err := c.control.Exec("INSERT INTO observed VALUES(?)", id); err != nil {
			t.Fatal(err)
		}
	}
	tx, err := c.control.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if c.verifyRenewal(t.Context(), tx, root, Renewal{}) == nil {
		t.Fatal("renewed with empty receipt and unspent state")
	}
}

type n1ClosingPeer struct {
	reservationEndpoint
	closed bool
}

func (p *n1ClosingPeer) Close() { p.closed = true }

func TestN1RetiresAfterMarker(t *testing.T) {
	for _, missing := range []bool{false, true} {
		c, _, _, _ := reserveFixture(t)
		c.spec.Records = N1StoreRoot + "/records/state.sqlite"
		if _, err := c.control.Exec("UPDATE activation SET manifest=?", Digest(c.spec.Bytes())); err != nil {
			t.Fatal(err)
		}
		a, b := &n1ClosingPeer{reservationEndpoint: c.peers[0].(reservationEndpoint)}, &n1ClosingPeer{reservationEndpoint: c.peers[1].(reservationEndpoint)}
		c.peers = [2]Endpoint{a, b}
		if missing {
			c.control.Close()
		}
		if err := c.Revoke(t.Context()); (err != nil) != missing {
			t.Fatalf("unexpected mirror result %v", err)
		}
		if !a.closed || !b.closed {
			t.Fatal("transport remained enrolled after marker")
		}
		if !missing {
			var retired int
			if err := c.control.QueryRow("SELECT revoked FROM activation").Scan(&retired); err != nil || retired != 1 {
				t.Fatal("missing retirement mirror", err)
			}
		}
	}
}
