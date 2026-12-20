package engineeradmission

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type earlyPeerKey struct{}
type earlyPeerCheck func(context.Context, contracts.AuthenticatedCaller) bool

// WithEarlyPeer retains the protected transport's live authority check.
func WithEarlyPeer(ctx context.Context, check earlyPeerCheck) context.Context {
	return context.WithValue(ctx, earlyPeerKey{}, check)
}
