//go:build syseng_codebasegraph

package firstneeds

import (
	"context"
	"database/sql"
	"reflect"
)

const N1StoreRoot = "/private/var/db/syseng-codebasegraph-needs"

func n1Scoped(s InstallSpec) bool { return s.Records == N1StoreRoot+"/records/state.sqlite" }

// NewN1Controller is called by the broker after independent store activation.
// It cannot be selected by a transported configuration.
func NewN1Controller(ctx context.Context, s InstallSpec, peers [2]Peer, control, journal *sql.DB, acquire func(context.Context) (func(), error)) (*Controller, error) {
	if !n1Scoped(s) || acquire == nil || !ValidN1Peers(peers) {
		return nil, ErrUnverified
	}
	return newController(ctx, s, peers, control, journal, acquire)
}

// Both endpoints must be revocable even when no request is pending.
func ValidN1Peers(peers [2]Peer) bool {
	for _, p := range peers {
		endpoint, ok := p.(interface {
			Endpoint
			Close()
		})
		if !ok {
			return false
		}
		value := reflect.ValueOf(endpoint)
		if value.Kind() == reflect.Pointer && value.IsNil() {
			return false
		}
	}
	return true
}
