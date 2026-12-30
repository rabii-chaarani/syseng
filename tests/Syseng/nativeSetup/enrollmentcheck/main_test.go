package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnrollmentEvidence(t *testing.T) {
	dir := t.TempDir()
	write := func(file, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("launch.exit", "0")
	write("postflight.exit", "0")
	write("postflight.log", gone+"\nNo service processes remain\n")
	const live = "Live cohort 2 3 4 5\n"
	const end = "Stable cohort 2 3 4 5\n" + gone + "\nOperation status 0 teardown status 0\nSystem jobs absent and private stores empty\n"
	const none = "Absent broker.sock\nAbsent host.sock\nAbsent dispatch.sock\nIssuer state empty\n"
	rows := []string{"Enrolled broker 3 reciprocal consumed closed " + strings.Repeat("3", 64), "Enrolled host 4 reciprocal consumed closed " + strings.Repeat("4", 64), "Enrolled dispatch 5 reciprocal consumed closed " + strings.Repeat("5", 64), "Verified substitute", "Verified replay", "Verified expiry", "Verified retirement", "Verified fresh restart", "Verified no inheritance"}
	full := live + strings.Join(rows, "\n") + "\n" + end
	write("launch.log", full)
	if err := verify(dir); err != nil {
		t.Fatal(err)
	}
	write("launch.log", live+none+end)
	if err := verify(dir); err != absent {
		t.Fatalf("expected absence, got %v", err)
	}
	reject := func(log string) {
		t.Helper()
		write("launch.log", log)
		if err := verify(dir); err == nil || err == absent {
			t.Errorf("accepted invalid evidence %q", log)
		}
	}
	reject(live + none + rows[0] + "\n" + end)
	reject(live + "Absent broker.sock\n" + strings.TrimPrefix(full, live))
	for _, marker := range []string{"Live cohort 2 3 4 5", "Stable cohort 2 3 4 5", gone} {
		write("launch.log", strings.Replace(full, marker, marker+" ", 1))
		if err := verify(dir); err == nil || err.Error() != "'"+marker+"' is not in list" {
			t.Errorf("missing %s: %v", marker, err)
		}
	}
	reject(live + full)
	reject(full + end)
	reject(strings.Replace(full, "2 3 4 5", "2 3 4 4", 1))
	reject(strings.Replace(full, "2 3 4 5", "2 3 4 6", 1))
	reject(live + gone + "\n" + strings.TrimPrefix(full, live))
	reject(strings.Replace(full, strings.Repeat("4", 64), strings.Repeat("3", 64), 1))
	reject(strings.Replace(full, "System jobs absent and private stores empty", "", 1))
	for _, row := range rows {
		reject(strings.Replace(full, row+"\n", "", 1))
		reject(strings.Replace(full, row, row+"\n"+row, 1))
		if strings.HasPrefix(row, "Enrolled") {
			reject(strings.Replace(full, row, row[:len(row)-1], 1))
		}
	}
	for _, file := range []string{"launch.exit", "postflight.exit"} {
		write(file, "1")
		reject(full)
		write(file, "0")
	}
	write("postflight.log", gone)
	reject(full)
}
