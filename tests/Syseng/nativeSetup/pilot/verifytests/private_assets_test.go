package pilot_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const observationProgram = `
import json, os, plistlib, sys
from pathlib import Path
ROOT = Path.cwd()
sys.path[:0] = [str(ROOT / "tests/Syseng/nativeSetup/pilot"), str(ROOT / "planning"), str(ROOT / "tests/model")]
import private_assets as assets
import verify
request = json.load(sys.stdin)
try:
    op = request["operation"]
    if op == "roles":
        value = assets.ROLES
    elif op == "job":
        value = plistlib.loads(assets.job_bytes())
    elif op == "verify_job":
        value = verify.job()
    elif op == "copy_pinned":
        assets.copy_pinned(Path(request["source"]), Path(request["destination"]), request["pin"])
        value = True
    elif op == "manifest":
        value = assets.manifest(Path(request["stage"]))
    elif op == "duration":
        value = assets.duration(request["value"])
    elif op == "build_env":
        value = assets.build_env()
    elif op == "inspect_template":
        verify.TEMPLATE = Path(request["template"])
        verify.inspect_template()
        value = True
    else:
        raise ValueError("unknown observation " + str(op))
    print(json.dumps({"value": value}))
except BaseException as error:
    print(json.dumps({"errorType": type(error).__name__, "error": str(error)}))
`

type observationResponse struct {
	Value     json.RawMessage `json:"value"`
	ErrorType string          `json:"errorType"`
	Error     string          `json:"error"`
}

func observe(t *testing.T, request map[string]any, env map[string]string) observationResponse {
	t.Helper()
	root := repositoryRoot(t)
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatalf("python3 is required: %v", err)
	}
	input, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, python, "-c", observationProgram)
	command.Dir = root
	command.Env = withEnvironment(os.Environ(), "PYTHONDONTWRITEBYTECODE", "1")
	for name, value := range env {
		command.Env = withEnvironment(command.Env, name, value)
	}
	command.Stdin = bytes.NewReader(input)
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		t.Fatalf("private asset observation failed: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	var result observationResponse
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("invalid private asset observation: %v: %s", err, stdout.String())
	}
	return result
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate pilot tests")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(source), "../../../../../"))
}

func withEnvironment(env []string, name, value string) []string {
	prefix := name + "="
	result := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if !strings.HasPrefix(entry, prefix) {
			result = append(result, entry)
		}
	}
	return append(result, prefix+value)
}

func requireObservationError(t *testing.T, response observationResponse, typeName, message string) {
	t.Helper()
	if response.ErrorType != typeName || !strings.Contains(response.Error, message) {
		t.Fatalf("got %s %q, want %s containing %q", response.ErrorType, response.Error, typeName, message)
	}
}

func TestFixedSystemJob(t *testing.T) {
	response := observe(t, map[string]any{"operation": "job"}, nil)
	if response.Error != "" {
		t.Fatal(response.Error)
	}
	var job map[string]any
	if err := json.Unmarshal(response.Value, &job); err != nil {
		t.Fatal(err)
	}
	if job["Label"] != "local.syseng.codebasegraph.needs" {
		t.Fatalf("job label %v", job["Label"])
	}
	if got := job["ProgramArguments"]; !equalJSON(got, []any{"/private/var/db/syseng-codebasegraph-install/bootstrap"}) {
		t.Fatalf("program arguments %v", got)
	}
	services, ok := job["MachServices"].(map[string]any)
	if !ok || services["local.syseng.codebasegraph.needs.adapter"] != true || services["local.syseng.codebasegraph.needs.host"] != true || len(services) != 2 {
		t.Fatalf("job services %v", job["MachServices"])
	}
	if job["KeepAlive"] != false || job["RunAtLoad"] != true || job["LaunchOnlyOnce"] != true || job["Umask"] != float64(0o077) {
		t.Fatalf("job lifecycle fields %v", job)
	}
	if _, exists := job["EnvironmentVariables"]; exists {
		t.Fatal("job exports environment variables")
	}
}

func TestOnlyReviewedRegularBytes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("private asset no-follow behavior is tested on Unix")
	}
	work, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source, destination := filepath.Join(work, "source"), filepath.Join(work, "copy")
	if err := os.WriteFile(source, []byte("expected"), 0600); err != nil {
		t.Fatal(err)
	}
	pin := digest([]byte("expected"))
	response := observe(t, map[string]any{"operation": "copy_pinned", "source": source, "destination": destination, "pin": pin}, nil)
	if response.Error != "" || response.Value == nil {
		t.Fatalf("copy failed: %s %s", response.ErrorType, response.Error)
	}
	if got, err := os.ReadFile(destination); err != nil || string(got) != "expected" {
		t.Fatalf("copied bytes %q: %v", got, err)
	}
	if err := os.WriteFile(source, []byte("different"), 0600); err != nil {
		t.Fatal(err)
	}
	response = observe(t, map[string]any{"operation": "copy_pinned", "source": source, "destination": filepath.Join(work, "other"), "pin": pin}, nil)
	requireObservationError(t, response, "ValueError", "unreviewed input")
	response = observe(t, map[string]any{"operation": "copy_pinned", "source": destination, "destination": destination, "pin": pin}, nil)
	requireObservationError(t, response, "FileExistsError", "File exists")
	link := filepath.Join(work, "alias")
	if err := os.Symlink(destination, link); err != nil {
		t.Fatal(err)
	}
	response = observe(t, map[string]any{"operation": "copy_pinned", "source": link, "destination": filepath.Join(work, "unsafe"), "pin": pin}, nil)
	requireObservationError(t, response, "ValueError", "canonical regular file")
}

func TestRefuseExtraFilesAndMissingRoles(t *testing.T) {
	response := observe(t, map[string]any{"operation": "roles"}, nil)
	var roles []string
	if err := json.Unmarshal(response.Value, &roles); err != nil {
		t.Fatal(err)
	}
	want := []string{"installer", "bootstrap", "controller", "broker", "engineer", "bridge", "adapter", "host"}
	if !equalStrings(roles, want) {
		t.Fatalf("roles %v want %v", roles, want)
	}
	response = observe(t, map[string]any{"operation": "manifest", "stage": t.TempDir()}, nil)
	requireObservationError(t, response, "ValueError", "incomplete or unexpected pilot assets")
}

func TestDurationsAndBuildIsolation(t *testing.T) {
	for _, invalid := range []struct{ value, message string }{
		{"0s", "invalid duration"}, {"unlimited", "invalid duration"},
		{"2562048h", "duration overflows Go time.Duration"}, {"9223372037s", "duration overflows Go time.Duration"},
		{"10000000000000000000000000m", "invalid duration"},
	} {
		t.Run(invalid.value, func(t *testing.T) {
			response := observe(t, map[string]any{"operation": "duration", "value": invalid.value}, nil)
			requireObservationError(t, response, "ValueError", invalid.message)
		})
	}
	response := observe(t, map[string]any{"operation": "duration", "value": "2m"}, nil)
	var seconds int
	if err := json.Unmarshal(response.Value, &seconds); err != nil || seconds != 120 {
		t.Fatalf("2m duration %d: %v", seconds, err)
	}
	cache := t.TempDir()
	response = observe(t, map[string]any{"operation": "build_env"}, map[string]string{"GOPATH": filepath.Join(cache, "go"), "GOCACHE": filepath.Join(cache, "cache")})
	var env map[string]string
	if err := json.Unmarshal(response.Value, &env); err != nil {
		t.Fatalf("invalid build environment: %v", err)
	}
	for key, value := range map[string]string{
		"GOPROXY": "off", "GOSUMDB": "off", "GOTOOLCHAIN": "local", "GOENV": "off", "GOVCS": "*:off",
		"CGO_ENABLED": "1", "GOOS": "darwin", "GOARCH": "arm64", "GOPATH": filepath.Join(cache, "go"), "GOCACHE": filepath.Join(cache, "cache"),
	} {
		if env[key] != value {
			t.Errorf("build environment %s=%q want %q", key, env[key], value)
		}
	}
	for _, key := range []string{"CGO_CFLAGS", "GOFLAGS"} {
		if _, exists := env[key]; exists {
			t.Errorf("build environment contains %s", key)
		}
	}
}

func TestVerifyJob(t *testing.T) {
	response := observe(t, map[string]any{"operation": "verify_job"}, nil)
	var job map[string]any
	if err := json.Unmarshal(response.Value, &job); err != nil {
		t.Fatal(err)
	}
	if job["Label"] != "local.syseng.codebasegraph.pilot" ||
		!equalJSON(job["ProgramArguments"], []any{"/private/var/db/syseng-codebasegraph-pilot/bootstrap"}) ||
		job["WorkingDirectory"] != "/private/var/empty" || job["RunAtLoad"] != true || job["KeepAlive"] != false || job["Umask"] != float64(0o077) ||
		job["StandardOutPath"] != "/private/var/db/syseng-codebasegraph-pilot/run.log" || job["StandardErrorPath"] != "/private/var/db/syseng-codebasegraph-pilot/errors.log" {
		t.Fatalf("verification job %v", job)
	}
}

func TestVerifyInspectTemplateUsesSyntheticTemplates(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("verify.py template checks require Unix /bin/sh")
	}
	valid := filepath.Join(t.TempDir(), "qualify.sh")
	if err := os.WriteFile(valid, []byte(validVerifyTemplate()), 0600); err != nil {
		t.Fatal(err)
	}
	response := observe(t, map[string]any{"operation": "inspect_template", "template": valid}, nil)
	if response.Error != "" {
		t.Fatalf("valid template rejected: %s", response.Error)
	}
	missing := filepath.Join(t.TempDir(), "missing.sh")
	response = observe(t, map[string]any{"operation": "inspect_template", "template": missing}, nil)
	requireObservationError(t, response, "SystemExit", "No reviewed system rehearsal installer")
	for _, test := range []struct{ name, template, want string }{
		{"missing input pin", strings.Replace(validVerifyTemplate(), "# @host@\n", "", 1), "missing or duplicate input pin for host"},
		{"duplicate input pin", validVerifyTemplate() + "# @host@\n", "missing or duplicate input pin for host"},
		{"missing stage pin", strings.Replace(validVerifyTemplate(), "# @stage@\n", "", 1), "installer must name one staging directory"},
		{"duplicate stage pin", validVerifyTemplate() + "# @stage@\n", "installer must name one staging directory"},
		{"missing verification marker", strings.Replace(validVerifyTemplate(), "# SYSENG_PILOT_VERIFIED\n", "", 1), "missing verification or teardown"},
		{"missing teardown", strings.Replace(validVerifyTemplate(), "bootout\n", "", 1), "missing verification or teardown"},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "qualify.sh")
			if err := os.WriteFile(path, []byte(test.template), 0600); err != nil {
				t.Fatal(err)
			}
			response := observe(t, map[string]any{"operation": "inspect_template", "template": path}, nil)
			requireObservationError(t, response, "SystemExit", test.want)
		})
	}
	invalidSyntax := filepath.Join(t.TempDir(), "qualify.sh")
	if err := os.WriteFile(invalidSyntax, []byte(validVerifyTemplate()+"if then\n"), 0600); err != nil {
		t.Fatal(err)
	}
	response = observe(t, map[string]any{"operation": "inspect_template", "template": invalidSyntax}, nil)
	requireObservationError(t, response, "CalledProcessError", "returned non-zero exit status")
}

func validVerifyTemplate() string {
	return "#!/bin/sh\n# @bootstrap@\n# @controller@\n# @broker@\n# @host@\n# @adapter@\n# @job.plist@\n# @stage@\n# SYSENG_PILOT_VERIFIED\nbootout\n"
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	counts := map[string]int{}
	for _, value := range left {
		counts[value]++
	}
	for _, value := range right {
		counts[value]--
	}
	for _, count := range counts {
		if count != 0 {
			return false
		}
	}
	return true
}

func equalJSON(got any, want []any) bool {
	data, _ := json.Marshal(got)
	var values []any
	if json.Unmarshal(data, &values) != nil || len(values) != len(want) {
		return false
	}
	for index := range values {
		if values[index] != want[index] {
			return false
		}
	}
	return true
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
