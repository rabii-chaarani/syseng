//go:build syseng_enrollment && cgo

package main

import (
	"time"
)

// Remain live for independent descriptor inspection. The administrator
// releases the cohort only after revoking access and observing closure.
func hold(until time.Time, r launchRoster, valid func() bool) error {
	for time.Now().Before(until) {
		// The administrator publishes this marker only after observing closure
		// with all peers live. A peer may then exit before our final poll.
		present := protected(root+"/finish", false, 0444)
		if present || !valid() {
			if r.Probe == 1 {
				if !present && lostHost(r, until) {
					return refusedHostLoss
				}
				return errRefused
			}
			if !protected(root+"/finish", false, 0444) || !released(r) || !time.Now().Before(until) {
				return errRefused
			}
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return errRefused
}
