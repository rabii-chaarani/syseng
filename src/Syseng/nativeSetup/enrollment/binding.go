//go:build syseng_enrollment

package enrollment

import (
	"crypto/ed25519"
	"time"
)

type bound struct {
	roster   Roster
	key      ed25519.PrivateKey
	now      func() time.Time
	live     func(Roster) bool
	deadline time.Time
}

func bind(r Roster, k ed25519.PrivateKey, now func() time.Time, live func(Roster) bool) *bound {
	if !r.valid() || len(k) != ed25519.PrivateKeySize || now == nil || live == nil {
		return nil
	}
	t := now()
	if t.Unix() < r.Start || t.Unix() >= r.End {
		return nil
	}
	remaining := time.Unix(r.End, 0).Sub(t)
	if remaining <= 0 || !t.Add(remaining).Equal(time.Unix(r.End, 0)) {
		return nil
	}
	b := &bound{r, append(ed25519.PrivateKey(nil), k...), now, live, t.Add(remaining)}
	if !b.current() {
		clear(b.key)
		return nil
	}
	return b
}
