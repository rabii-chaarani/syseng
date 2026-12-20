package firstneeds

import (
	"errors"
	"sync/atomic"
)

func BeforeEntry(f func() error) Reservation { return Reservation{use: f, spent: new(atomic.Bool)} }

func (r Reservation) Spend() error {
	if r.use == nil || !r.spent.CompareAndSwap(false, true) {
		return errors.New("missing or consumed reservation")
	}
	return r.use()
}
