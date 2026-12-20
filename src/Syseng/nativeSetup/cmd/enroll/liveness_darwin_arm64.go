//go:build syseng_enrollment && cgo

package main

func alive(r launchRoster) bool {
	if !foreground() {
		return false
	}
	for i, id := range r.Roles {
		if id.Born == 0 || birthTime(i, id.PID) != id.Born {
			return false
		}
	}
	return true
}
