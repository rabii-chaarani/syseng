//go:build syseng_enrollment

package enrollment

import (
	"crypto/ed25519"
	"crypto/rand"
	"time"
)

func NewController(r Roster, k ed25519.PrivateKey, now func() time.Time, live func(Roster) bool) *Controller {
	b := bind(r, k, now, live)
	if b == nil {
		return nil
	}
	return &Controller{binding: b}
}

func (c *Controller) valid() bool {
	if c.binding.current() {
		return true
	}
	c.binding.retire()
	return false
}
func (c *Controller) Begin(role Role) (Challenge, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !role.peer() || !c.valid() || c.grants[role].state != fresh {
		return Challenge{}, ErrRefused
	}
	ch := Challenge{Role: role, Public: c.binding.public()}
	rand.Read(ch.Nonce[:])
	c.grants[role] = grant{state: offered, challenge: ch}
	return ch, nil
}
