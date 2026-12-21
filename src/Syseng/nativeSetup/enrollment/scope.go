//go:build syseng_enrollment

package enrollment

import "math"

// WellFormed checks the immutable roster before or after live corroboration.
func (r Roster) WellFormed(corroborated bool) bool {
	if r.Probe > 1 || r.Scope != ScopeDigest() {
		return false
	}
	for role := Broker; role <= Dispatch; role++ {
		if r.Grants[role-1] != r.GrantID(role) {
			return false
		}
	}
	if r.Generation == [32]byte{} || r.Session == 0 || r.Session == math.MaxUint32 || r.Start <= 0 || r.End <= r.Start {
		return false
	}
	return r.rolesValid(corroborated)
}
