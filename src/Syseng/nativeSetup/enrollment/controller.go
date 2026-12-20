//go:build syseng_enrollment

package enrollment

import (
	"sync"
)

type phase uint8

const (
	fresh phase = iota
	offered
	consumed
	confirmed
	closed
)

type grant struct {
	state     phase
	challenge Challenge
	proof     Proof
	receipt   Signature
	ack       Signature
}
type Controller struct {
	mu      sync.Mutex
	binding *bound
	grants  [4]grant
}
