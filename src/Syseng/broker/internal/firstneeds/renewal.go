package firstneeds

import (
	"bytes"
)

// Renewal is an installer decision over two signed-manifest identities.
// Receipt is empty only before spend. It never proves a Records commit.
type Renewal struct {
	Prior, Next       InstallSpec
	Receipt           string
	Signature, Permit []byte
}

// Frozen retains the exact installer bytes across asynchronous role checks.
func (r Renewal) Frozen() Renewal {
	return Renewal{
		Prior: r.Prior.Frozen(), Next: r.Next.Frozen(), Receipt: r.Receipt,
		Signature: bytes.Clone(r.Signature), Permit: bytes.Clone(r.Permit),
	}
}
