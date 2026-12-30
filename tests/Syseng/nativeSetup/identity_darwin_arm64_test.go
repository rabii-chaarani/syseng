package nativeSetup_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestInstalledEntryIdentity(t *testing.T) {
	if os.Getuid() == 0 {
		t.Fatal("Use an ordinary login without optimization")
	}
	dir, err := os.MkdirTemp("/private/tmp", "entry-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	exe := filepath.Join(dir, "syseng")
	build := exec.Command("go", "build", "-mod=readonly", "-o", exe, "./src/Syseng/cmd/syseng")
	build.Dir = "../../.."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	for _, c := range []struct{ role, identity, plist, label, path, user string }{
		{"controller", "controller", "controller", "local.syseng.native-control-407", "issuer/syseng", "_syseng_ctl"},
		{"broker", "service", "service", "local.syseng.native-test-407", "deployment/bin/syseng", "_syseng_test"},
	} {
		t.Run(c.role, func(t *testing.T) {
			entry := "managed-" + c.role
			for _, args := range [][]string{nil, {"-config", "user.json"}, {"-endpoint", "local.rogue"}, {"-exe", "/usr/bin/true"}} {
				want := "managed " + c.role + " rejects arguments"
				if len(args) == 0 {
					want = "managed " + c.role + " requires the installed " + c.identity + " identity"
				}
				checkRefusal(t, exe, entry, args, want)
			}
			data, err := exec.Command("/usr/bin/plutil", "-convert", "json", "-o", "-", "../../../src/Syseng/nativeSetup/"+c.plist+".plist").Output()
			if err != nil {
				t.Fatal(err)
			}
			var job map[string]any
			if err := json.Unmarshal(data, &job); err != nil {
				t.Fatal(err)
			}
			want := map[string]any{"Label": c.label, "ProgramArguments": []any{"/private/var/db/syseng-native-test-407/" + c.path, entry},
				"UserName": c.user, "GroupName": c.user, "RunAtLoad": false, "KeepAlive": false, "Umask": float64(63), "WorkingDirectory": "/private/var/empty"}
			if !reflect.DeepEqual(job, want) {
				t.Fatalf("job %v, want %v", job, want)
			}
		})
	}
}

func checkRefusal(t *testing.T, exe, entry string, args []string, want string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, append([]string{entry}, args...)...)
	cmd.Dir = "../../.."
	cmd.Env = []string{"PATH=/usr/bin:/bin", "SYSENG_ENABLE_NATIVE_DESIGN=1", "SYSENG_TEST_ENDPOINT=rogue", "SYSENG_MANAGED=1"}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 || len(stdout) != 0 || strings.TrimSpace(stderr.String()) != want {
		t.Errorf("%s %v: got %v stdout %q stderr %q, want exit 1 and %q", entry, args, err, stdout, stderr.String(), want)
	}
}
