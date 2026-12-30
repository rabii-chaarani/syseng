//go:build unix

package pilot_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const reviewedInstallerPreamble = `#!/bin/sh
# Render with private_assets.py. Only the reviewed literal script and
# matching assets are eligible for this one-Mac installation.
set -eu
umask 077
export PATH=/usr/bin:/bin:/usr/sbin:/sbin LC_ALL=C
cd /
test "$#" = 0 && test "$(id -u)" = 0 && test "$(id -g)" = 0 || exit 77
`

func installerSource(t *testing.T) string {
	t.Helper()
	path := filepath.Join(repositoryRoot(t), "src", "Syseng", "nativeSetup", "pilot", "private_install.sh")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestInstallerIsReviewedAndUnprivilegedGuardRefuses(t *testing.T) {
	text := installerSource(t)
	if !strings.HasPrefix(text, reviewedInstallerPreamble) {
		t.Fatal("installer no longer places the full UID/GID guard before system probes")
	}
	guardIndex, systemProbe := strings.Index(text, "|| exit 77"), strings.Index(text, "stat -f")
	if guardIndex < 0 || systemProbe < 0 || guardIndex > systemProbe {
		t.Fatal("unprivileged guard does not precede system probes")
	}
	for token, expected := range map[string]int{"@stage@": 1, "@verified-files@": 1, "@destinations@": 1} {
		if got := strings.Count(text, token); got != expected {
			t.Errorf("installer has %d occurrences of %s, want %d", got, token, expected)
		}
	}
	response := observe(t, map[string]any{"operation": "roles"}, nil)
	var roles []string
	if err := json.Unmarshal(response.Value, &roles); err != nil {
		t.Fatal(err)
	}
	for _, role := range roles {
		if !strings.Contains(text, role) {
			t.Errorf("installer omits role %s", role)
		}
	}
	if !strings.Contains(text, "syseng-codebasegraph-needs") || strings.Contains(text, "syseng-native-test-407") || strings.Contains(text, "rm -") || !strings.Contains(text, "effect.lock") {
		t.Fatal("installer source is stale or lacks the effect lock")
	}
	if err := exec.Command("/bin/sh", "-n", filepath.Join(repositoryRoot(t), "src", "Syseng", "nativeSetup", "pilot", "private_install.sh")).Run(); err != nil {
		t.Fatalf("installer syntax: %v", err)
	}
	if os.Geteuid() == 0 {
		t.Skip("the original test checks the unprivileged guard only as a desktop user")
	}
	command := exec.Command("/bin/sh", filepath.Join(repositoryRoot(t), "src", "Syseng", "nativeSetup", "pilot", "private_install.sh"))
	if err := command.Run(); command.ProcessState == nil || command.ProcessState.ExitCode() != 77 {
		t.Fatalf("unprivileged guard exit %v, want 77 (run error %v)", command.ProcessState, err)
	}
}

func TestRetirementGuardNeverLooksLikeFreshMachine(t *testing.T) {
	text := installerSource(t)
	start := strings.Index(text, "for path in ")
	if start < 0 {
		t.Fatal("retirement guard is missing")
	}
	relativeEnd := strings.Index(text[start:], "done")
	if relativeEnd < 0 {
		t.Fatal("retirement guard has no terminator")
	}
	guard := text[start : start+relativeEnd+len("done")]
	base := filepath.Join(t.TempDir(), "pilot")
	roots := []string{base + "-install", base + "-needs", base + "-authority", base + "-controller"}
	check := func() int {
		script := "base=$1; root=$2; data=$3; authority=$4; controller=$5; " + guard
		args := append([]string{"-c", script, "check", base}, roots...)
		command := exec.Command("/bin/sh", args...)
		if err := command.Run(); command.ProcessState == nil {
			t.Fatalf("shell guard did not start: %v", err)
		}
		return command.ProcessState.ExitCode()
	}
	if got := check(); got != 0 {
		t.Fatalf("fresh temporary paths returned %d, want 0", got)
	}
	archive := base + "-retired-7fecbb57"
	if err := os.Symlink(filepath.Join(filepath.Dir(base), "missing"), archive); err != nil {
		t.Fatal(err)
	}
	if got := check(); got != 73 {
		t.Fatalf("broken retirement symlink returned %d, want 73", got)
	}
	if err := os.Remove(archive); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(archive, 0700); err != nil {
		t.Fatal(err)
	}
	for _, root := range roots {
		if err := os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for index := len(roots) - 1; index >= 0; index-- {
		root := roots[index]
		if err := os.Rename(root, filepath.Join(archive, filepath.Base(root))); err != nil {
			t.Fatal(err)
		}
		if got := check(); got != 73 {
			t.Fatalf("retired directory %s returned %d, want 73", root, got)
		}
	}
}

func TestPrivilegedTransferUsesPinnedNoFollowStreams(t *testing.T) {
	text := installerSource(t)
	if strings.Contains(text, "install -o 0") || !strings.Contains(text, "O_NOFOLLOW") || !strings.Contains(text, "O_EXCL") || !strings.Contains(text, "sysread") || !strings.Contains(text, "/usr/bin/env -i") {
		t.Fatal("installer transfer is not constrained to no-follow exclusive streams")
	}
	if strings.Index(text, "sysread") > strings.Index(text, `mkdir -m 700 "$root"`) {
		t.Fatal("installer creates the root before verifying transferred bytes")
	}
}

func TestOnlyBoundedReviewedBytesAreTransferred(t *testing.T) {
	if os.Geteuid() != 501 {
		t.Skip("desktop-only offline copy test")
	}
	if info, err := os.Stat("/private/tmp"); err != nil || !info.IsDir() {
		t.Skip("bounded copy fixture requires /private/tmp")
	}
	if _, err := os.Stat("/usr/bin/perl"); err != nil {
		t.Skip("bounded copy fixture requires /usr/bin/perl")
	}
	text := installerSource(t)
	start := strings.Index(text, "<<'PREFLIGHT'\n")
	if start < 0 {
		t.Fatal("preflight program is missing")
	}
	program := text[start+len("<<'PREFLIGHT'\n"):]
	end := strings.Index(program, "\nPREFLIGHT")
	if end < 0 {
		t.Fatal("preflight program has no heredoc terminator")
	}
	program = program[:end]
	body := bytes.Repeat([]byte("a"), 70000)
	pin := sha256.Sum256(body)
	verified := fmt.Sprintf("0 %d %x", len(body), pin)
	script := strings.Replace(program, "@verified-files@", verified, 1) + "\n"
	for _, test := range []struct {
		name string
		data []byte
	}{{"exact", body}, {"altered", bytes.Repeat([]byte("b"), len(body))}, {"short", body[:len(body)-1]}, {"extra", append(bytes.Clone(body), 'a')}} {
		t.Run(test.name, func(t *testing.T) {
			input, err := os.CreateTemp("/private/tmp", "n1-assets-")
			if err != nil {
				t.Fatal(err)
			}
			name := input.Name()
			defer os.Remove(name)
			if _, err := input.Write(test.data); err != nil {
				t.Fatal(err)
			}
			if err := input.Close(); err != nil {
				t.Fatal(err)
			}
			vault := t.TempDir()
			command := exec.Command("/usr/bin/perl", "-", name, vault)
			command.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}
			command.Stdin = strings.NewReader(script)
			var stderr bytes.Buffer
			command.Stderr = &stderr
			err = command.Run()
			accepted := err == nil
			if accepted != (test.name == "exact") {
				t.Fatalf("preflight accepted=%t for %s: %v %s", accepted, test.name, err, stderr.String())
			}
			if test.name == "exact" {
				copied, err := os.ReadFile(filepath.Join(vault, "0"))
				if err != nil || !bytes.Equal(copied, body) {
					t.Fatalf("verified byte stream mismatch: %v", err)
				}
			}
		})
	}
}
