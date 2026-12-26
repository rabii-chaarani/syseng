//go:build syseng_pilot && cgo && darwin && arm64

package main

import (
	"os"
	"testing"
)

func TestPilotRoleIsBuildPinned(t *testing.T) {
	old, had := os.LookupEnv("SYSENG_PILOT_ROLE")
	if err := os.Setenv("SYSENG_PILOT_ROLE", "host"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if had {
			_ = os.Setenv("SYSENG_PILOT_ROLE", old)
		} else {
			_ = os.Unsetenv("SYSENG_PILOT_ROLE")
		}
	}()

	got, err := roleForLaunch(nil)
	if err != nil || got != buildRole {
		t.Fatalf("environment changed the build-pinned role: got %q, err %v", got, err)
	}
	if _, err := roleForLaunch([]string{"host"}); err == nil {
		t.Fatal("accepted an argument-selected role")
	}
}
