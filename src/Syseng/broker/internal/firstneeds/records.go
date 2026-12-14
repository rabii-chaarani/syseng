package firstneeds

import (
	"context"
	"sync/atomic"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type Records interface {
	FirstNeedsReady(context.Context, api.AgentAttempt, State, Check) error
	CreateFirstNeeds(context.Context, api.AgentAttempt, State, bc.UC01FirstNeedsCreate, Check, Reservation) (*bc.UC01FirstNeedsSettlement, error)
	ReadFirstNeeds(context.Context, api.AgentAttempt, State, bc.UC01FirstNeedsRead, Check) (*bc.UC01FirstNeedsReadback, error)
}

// Only the trusted broker can construct these one-shot calls. A serialized
// writer admission, or a value reconstructed from storage, is insufficient.
type Check struct {
	use   func(context.Context, bc.StoredAttemptPolicy) error
	spent *atomic.Bool
}

// Reservation spends the one-use protected journal slot. A rolled-back
// Records write cannot release the committed reservation.
type Reservation struct {
	use   func() error
	spent *atomic.Bool
}
