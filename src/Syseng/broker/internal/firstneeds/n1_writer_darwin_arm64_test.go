//go:build syseng_codebasegraph && cgo

package firstneeds

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"path/filepath"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type reservationEndpoint struct{ private ed25519.PrivateKey }

func (p reservationEndpoint) Respond(_ context.Context, ch Challenge) ([]byte, error) {
	return ed25519.Sign(p.private, ch.Bytes()), nil
}

func (p reservationEndpoint) Observe(_ context.Context, r Role, _ Request) (bc.UC01ManagedMessageEvidence, error) {
	var m bc.UC01ManagedMessageEvidence
	m.Enrollment.PeerProcessId = r.PID
	m.Enrollment.Channel = r.Channel
	return m, nil
}

func reserveFixture(t *testing.T) (*Controller, Grant, Request, bc.UC01FirstNeedsEffectKey) {
	t.Helper()
	c := n1EffectFixture(t)
	c.control.SetMaxOpenConns(1)
	path := filepath.Join(t.TempDir(), "journal.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err = db.Exec("CREATE TABLE first_needs(project,proof,generation,retained); INSERT INTO first_needs VALUES('codebaseGraph','','',NULL)"); err != nil {
		t.Fatal(err)
	}
	if _, err = c.control.Exec("ATTACH DATABASE ? AS reservation", path); err != nil {
		t.Fatal(err)
	}
	c.journal = db
	k := bc.UC01FirstNeedsEffectKey{EffectId: "first", Caller: c.spec.Caller, Exchange: bc.EvidenceExchange{RequestId: "request", InvocationId: "invocation"}}
	k.Schedule = bc.UC01DraftStageSchedule{EffectiveOrder: []string{"Needs", "Use cases", "Requirements and verification planning", "Behaviour, architecture and interfaces", "Completed verification cases", "Final validation"}, FinalStage: "Final validation"}
	k.Schedule.PendingStages = []string(k.Schedule.EffectiveOrder[:5])
	q := Request{Purpose: "create", Reference: k.EffectId, Exchange: k.Exchange}
	var g Grant
	for i, ch := range []bc.UC01ManagedChannel{bc.UC01ManagedChannelAgentDispatch, bc.UC01ManagedChannelHostObservation} {
		pub, priv, e := ed25519.GenerateKey(nil)
		if e != nil {
			t.Fatal(e)
		}
		c.spec.Roles[i] = Role{Channel: ch, Public: pub, PID: int64(20 + i)}
		c.peers[i] = reservationEndpoint{priv}
	}
	if _, err = c.control.Exec("UPDATE activation SET manifest=?", Digest(c.spec.Bytes())); err != nil {
		t.Fatal(err)
	}
	for i, m := range []*bc.UC01ManagedMessageEvidence{&g.Session.Dispatch, &g.Session.Observation} {
		*m, err = c.prove(t.Context(), q, i)
		if err != nil {
			t.Fatal(err)
		}
	}
	return c, g, q, k
}

func TestN1RevocationBetweenSpendAndWriter(t *testing.T) {
	for _, mode := range []string{"settled", "revoked", "cancelled"} {
		t.Run(mode, func(t *testing.T) {
			c, g, q, k := reserveFixture(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			acquired, released, writes := 0, 0, 0
			c.acquire = func(ctx context.Context) (func(), error) {
				if ctx.Err() != nil || (mode == "revoked" && released != 0) {
					return nil, ErrUnverified
				}
				acquired++
				return func() {
					released++
					if mode == "cancelled" {
						cancel()
					}
				}, nil
			}
			use := func(g Grant) error {
				if e := g.Reserve(k, nil); e != nil {
					return e
				}
				if acquired != 2 || released != 1 {
					t.Fatal("unprotected writer entry")
				}
				writes++
				return nil
			}
			err := c.withLease(ctx, q, g, use)
			if (err == nil) != (mode == "settled") || (writes == 1) != (mode == "settled") || acquired != released {
				t.Fatalf("result %v, writes %d, acquisitions %d, releases %d", err, writes, acquired, released)
			}
			var receipt string
			if e := c.control.QueryRow("SELECT receipt FROM activation").Scan(&receipt); e != nil || receipt != keyDigest(k) {
				t.Fatal("lost reservation", e)
			}
			c.acquire = func(context.Context) (func(), error) { return func() {}, nil }
			if c.withLease(t.Context(), q, g, use) == nil {
				t.Fatal("replayed spent reservation")
			}
		})
	}
}
