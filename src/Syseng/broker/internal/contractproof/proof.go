// Package contractproof binds a single provider handoff to a private broker
// invocation. The proof never crosses the model or public wire boundary.
package contractproof

import (
	"context"
	"sync/atomic"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type key struct{}

// Enroll returns the owner context and the sole attestation capability. Only
// the broker peer calls the latter, after checking the request against its
// allocated exchange and obtaining evidence from the dedicated inspector.
func Enroll(ctx context.Context) (context.Context, func(*bc.ModelEvidenceResult)) {
	slot := new(atomic.Pointer[bc.ModelEvidenceResult])
	return context.WithValue(ctx, key{}, slot), slot.Store
}

// Consume requires identity of the actual handoff, not equivalent contents.
// The owner separately validates the exchange and bound selection.
func Consume(ctx context.Context, result *bc.ModelEvidenceResult) bool {
	slot, ok := ctx.Value(key{}).(*atomic.Pointer[bc.ModelEvidenceResult])
	return ok && result != nil && slot.CompareAndSwap(result, nil)
}
