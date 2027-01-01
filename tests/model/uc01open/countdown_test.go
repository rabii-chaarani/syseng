package uc01open

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestCountdownSimulation(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "../../.."))
	args := []string{"-no-record-cache", "-warnings-as-errors", "-format", "json", "-action", "Countdown::exercise", "tests/model/uc01open/testdata/countdown/timer.sysml"}
	pins := runObservation(t, root, "sysml", "countdown", args)
	for key, want := range map[string]string{"beforeExpiry": "false", "atExpiry": "true", "afterExpiry": "false", "remaining": "0"} {
		if got := pins[key]; got != want {
			t.Errorf("%s = %q, expected %s", key, got, want)
		}
	}
}
