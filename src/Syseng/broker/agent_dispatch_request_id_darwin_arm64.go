//go:build darwin && arm64

package broker

import (
	"encoding/json"

	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func validUnixAgentSessionID(session string) bool {
	return observationwire.ValidSessionID(session)
}

func scopedUnixAgentRequestID(session string, raw json.RawMessage) (string, error) {
	return observationwire.ScopeRawSessionRequestID(session, raw)
}
