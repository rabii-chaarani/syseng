//go:build syseng_enrollment

package nativeSetup_test

import (
	"math"
	"testing"
	"time"

	e "github.com/rabii-chaarani/syseng/src/Syseng/nativeSetup/enrollment"
)

func TestEnrollmentRequiresNativeIdentity(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*e.Roster)
	}{
		{"unset audit session", func(r *e.Roster) { r.Session = math.MaxUint32 }},
		{"negative controller pid", func(r *e.Roster) { r.Roles[e.ControllerRole].PID = math.MaxInt32 + 1 }},
		{"negative host version", func(r *e.Roster) { r.Roles[e.Host].Version = math.MaxInt32 + 1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := makeTrial(t)
			r := f.roster
			tc.change(&r)
			now := func() time.Time { return f.now }
			live := func(observed e.Roster) bool { return observed == r }
			if r.WellFormed(true) || e.NewController(r, key(1), now, live) != nil || e.NewParticipant(r, e.Host, key(3), now, live) != nil {
				t.Error("accepted invalid identity after corroboration")
			}
			for i := range r.Roles {
				r.Roles[i].Born = 0
			}
			if r.WellFormed(false) {
				t.Error("accepted invalid identity before corroboration")
			}
		})
	}
}

func TestSessionChangeRetiresLaunchProof(t *testing.T) {
	f := makeTrial(t)
	_, proof := f.offer(t, e.Host)
	f.roster.Session++
	if _, err := f.ctl.Consume(e.Host, proof); err == nil {
		t.Fatal("admitted proof in another session")
	}
	f.roster.Session--
	if _, err := f.ctl.Consume(e.Host, proof); err == nil {
		t.Fatal("restored session revived launch proof")
	}
}
