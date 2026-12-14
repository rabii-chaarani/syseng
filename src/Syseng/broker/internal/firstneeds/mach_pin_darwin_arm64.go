//go:build cgo

package firstneeds

import (
	"encoding/hex"
	"math"
	"strings"
)

// MachPin travels only through protected launch handoff. Hash is the
// expected peer CodeDirectory hash. Secret is unique to this process pair.
type MachPin struct {
	Service, Hash string
	PID, UID      int
	Secret        [32]byte
}

func (p MachPin) valid() bool {
	hash, err := hex.DecodeString(p.Hash)
	// Check the signed width before crossing into the native process API.
	return err == nil && len(hash) == 20 && p.PID > 0 && p.PID <= math.MaxInt32 &&
		p.UID >= 0 && p.UID <= math.MaxInt32 && p.Secret != [32]byte{} &&
		p.Service != "" && !strings.ContainsRune(p.Service, 0)
}
