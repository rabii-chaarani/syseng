//go:build syseng_enrollment && cgo

package main

// The independent admin supplies PID/version. Kernel starts are separate,
// process-observed corroboration included by every role in its signatures.
func corroborate(r *launchRoster) bool {
	for i, id := range r.Roles {
		if id.Born != 0 || id.Version == 0 || id.PID < 2 {
			return false
		}
		r.Roles[i].Born = birthTime(i, id.PID)
		if r.Roles[i].Born == 0 {
			return false
		}
	}
	return alive(*r)
}
