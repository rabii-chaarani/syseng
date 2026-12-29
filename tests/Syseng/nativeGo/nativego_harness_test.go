//go:build darwin && arm64 && syseng_native_go_test

package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

const (
	nativeGoTool   = "syseng_generate_source"
	nativeGoDesign = "syseng_design"
	nativeGoEntry  = "model/client.sysml"
	nativeGoModule = "example.invalid/source-proof"
)

var nativeGoUnreleasedBackends = []string{"Rust", "TypeScript", "JavaScript"}

const nativeGoClientSysML = `package Client {
    private import ScalarValues::Boolean;
    private import Logic::Ready;
    calc def Use {
        in attribute left : Boolean;
        in attribute right : Boolean;
        return attribute result : Boolean = Ready(left, right);
    }
}
`

const nativeGoLogicSysML = `package Logic {
    private import ScalarValues::Boolean;
    calc def Ready {
        in attribute left : Boolean;
        in attribute right : Boolean;
        return attribute result : Boolean = EXPRESSION;
    }
}
`

const nativeGoClientGo = `package client

import "example.invalid/source-proof/Logic"

func Use(left bool, right bool) bool {
	return logic.Ready(left, right)
}
`

const nativeGoLogicGo = `package logic

func Ready(left bool, right bool) bool {
	return left OPERATOR right
}
`

const nativeGoTruthTable = `package main

import (
	"fmt"
	"example.invalid/source-proof/Client"
)

func main() {
	fmt.Println(client.Use(false, false), client.Use(false, true), client.Use(true, false), client.Use(true, true))
}
`

type nativeGoInputs struct {
	Repository string
	Go         string
	Git        string
	SysML      string
	OpenSSL    string
	Codex      string
}

var nativeGoCacheOnce sync.Once
var nativeGoCacheVars []string
var nativeGoCacheErr error

func nativeGoInputsFor(t *testing.T, needCodex, needOpenSSL bool) nativeGoInputs {
	t.Helper()
	working, err := os.Getwd()
	if err != nil {
		t.Fatal("cannot locate nativeGo tests")
	}
	repository := filepath.Clean(filepath.Join(working, "../../.."))
	inputs := nativeGoInputs{
		Repository: repository,
		Go:         nativeGoToolPath(t, "SYSENG_NATIVE_GO_EXECUTABLE", "go", true),
		Git:        nativeGoToolPath(t, "SYSENG_NATIVE_GIT_EXECUTABLE", "git", true),
		SysML:      nativeGoToolPath(t, "SYSENG_NATIVE_SYSML_EXECUTABLE", "sysml", true),
		OpenSSL:    nativeGoToolPath(t, "SYSENG_NATIVE_OPENSSL_EXECUTABLE", "openssl", needOpenSSL),
		Codex:      nativeGoToolPath(t, "SYSENG_NATIVE_CODEX_EXECUTABLE", "codex", needCodex),
	}
	if _, err := nativeGoResolveCaches(inputs.Go); err != nil {
		t.Fatalf("resolve the selected Go SDK's existing build/module caches: %v", err)
	}
	return inputs
}

func nativeGoToolPath(t *testing.T, envName, lookup string, required bool) string {
	t.Helper()
	value := os.Getenv(envName)
	if value == "" {
		found, err := exec.LookPath(lookup)
		if err != nil {
			if required {
				t.Fatalf("set %s to the required %s executable: %v", envName, lookup, err)
			}
			return ""
		}
		value = found
	}
	abs, err := filepath.Abs(value)
	if err != nil {
		t.Fatalf("resolve %s: %v", envName, err)
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		t.Fatalf("resolve executable %s: %v", value, err)
	}
	return resolved
}

func nativeGoTempEnv(root string, additions map[string]string) []string {
	env := []string{
		"PATH=" + nativeGoPath(),
		"HOME=" + root,
		"CODEX_HOME=" + root,
		"TMPDIR=" + root,
		"GOPROXY=off",
		"GOSUMDB=off",
		"GOTOOLCHAIN=local",
		"SYSENG_ENABLE_MACOS_WORKER=1",
		"NO_PROXY=127.0.0.1,localhost",
	}
	if caches, err := nativeGoResolveCaches(""); err == nil {
		env = append(env, caches...)
	}
	for key, value := range additions {
		env = nativeGoSetEnv(env, key, value)
	}
	return env
}

func nativeGoResolveCaches(goPath string) ([]string, error) {
	nativeGoCacheOnce.Do(func() {
		if goCache, moduleCache := os.Getenv("GOCACHE"), os.Getenv("GOMODCACHE"); goCache != "" && moduleCache != "" {
			nativeGoCacheVars = []string{"GOCACHE=" + goCache, "GOMODCACHE=" + moduleCache}
			return
		}
		if goPath == "" {
			goPath = os.Getenv("SYSENG_NATIVE_GO_EXECUTABLE")
		}
		if goPath == "" {
			var err error
			goPath, err = exec.LookPath("go")
			if err != nil {
				nativeGoCacheErr = err
				return
			}
		}
		command := exec.Command(goPath, "env", "-json", "GOCACHE", "GOMODCACHE")
		command.Env = nativeGoSetEnv(nativeGoSetEnv(os.Environ(), "GOTOOLCHAIN", "local"), "GOPROXY", "off")
		output, err := command.Output()
		if err != nil {
			nativeGoCacheErr = err
			return
		}
		var cache map[string]string
		if err := json.Unmarshal(output, &cache); err != nil || cache["GOCACHE"] == "" || cache["GOMODCACHE"] == "" {
			nativeGoCacheErr = fmt.Errorf("go env returned invalid cache paths %q", output)
			return
		}
		goCache, moduleCache := cache["GOCACHE"], cache["GOMODCACHE"]
		if value := os.Getenv("GOCACHE"); value != "" {
			goCache = value
		}
		if value := os.Getenv("GOMODCACHE"); value != "" {
			moduleCache = value
		}
		nativeGoCacheVars = []string{"GOCACHE=" + goCache, "GOMODCACHE=" + moduleCache}
	})
	if nativeGoCacheErr != nil {
		return nil, nativeGoCacheErr
	}
	return append([]string(nil), nativeGoCacheVars...), nil
}

func nativeGoPath() string {
	if path := os.Getenv("PATH"); path != "" {
		return path
	}
	return "/opt/homebrew/bin:/usr/bin:/bin"
}

func nativeGoSetEnv(env []string, name, value string) []string {
	result := make([]string, 0, len(env)+1)
	for _, entry := range env {
		key, _, ok := strings.Cut(entry, "=")
		if !ok || key != name {
			result = append(result, entry)
		}
	}
	return append(result, name+"="+value)
}

func nativeGoReadFileHash(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func nativeGoRun(t *testing.T, ctx context.Context, directory string, environment []string, executable string, args ...string) []byte {
	t.Helper()
	command := exec.CommandContext(ctx, executable, args...)
	command.Dir = directory
	command.Env = environment
	command.WaitDelay = 2 * time.Second
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %s: %v\n%s", executable, strings.Join(args, " "), err, output)
	}
	return output
}

func nativeGoGit(t *testing.T, inputs nativeGoInputs, directory string, args ...string) string {
	t.Helper()
	env := nativeGoSetEnv(nativeGoTempEnv(directory, nil), "GIT_CONFIG_NOSYSTEM", "1")
	env = nativeGoSetEnv(env, "GIT_CONFIG_GLOBAL", os.DevNull)
	env = nativeGoSetEnv(env, "GIT_TERMINAL_PROMPT", "0")
	env = nativeGoSetEnv(env, "GIT_OPTIONAL_LOCKS", "0")
	env = nativeGoSetEnv(env, "GIT_NO_LAZY_FETCH", "1")
	env = nativeGoSetEnv(env, "LC_ALL", "C")
	env = nativeGoSetEnv(env, "TZ", "UTC")
	return strings.TrimSpace(string(nativeGoRun(t, t.Context(), directory, env, inputs.Git, args...)))
}

type nativeGoSnapshot struct {
	ProjectID    string `json:"ProjectID"`
	SelectionKey string `json:"SelectionKey"`
	GitDir       string `json:"GitDir"`
	CommitID     string `json:"CommitID"`
}

func nativeGoMakeSnapshots(t *testing.T, inputs nativeGoInputs, root string) (string, []nativeGoSnapshot) {
	t.Helper()
	repository := filepath.Join(root, "source")
	if err := os.MkdirAll(filepath.Join(repository, "model"), 0o700); err != nil {
		t.Fatal(err)
	}
	nativeGoGit(t, inputs, repository, "init", "-q", "--initial-branch=main")
	nativeGoGit(t, inputs, repository, "config", "user.name", "UC05 native verification")
	nativeGoGit(t, inputs, repository, "config", "user.email", "uc05-native@example.invalid")
	writeNativeGoFile(t, repository, "go.mod", "module "+nativeGoModule+"\n\ngo 1.27\n", 0o600)
	writeNativeGoFile(t, repository, nativeGoEntry, nativeGoClientSysML, 0o600)
	decoy := strings.Replace(nativeGoLogicSysML, "package Logic", "package Decoy", 1)
	decoy = strings.Replace(decoy, "EXPRESSION", "false", 1)
	writeNativeGoFile(t, repository, "model/decoy.sysml", decoy, 0o600)
	logic := filepath.Join(repository, "model/logic.sysml")
	var snapshots []nativeGoSnapshot
	for _, operator := range []string{"and", "or"} {
		if err := os.WriteFile(logic, []byte(strings.Replace(nativeGoLogicSysML, "EXPRESSION", "left "+operator+" right", 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		nativeGoGit(t, inputs, repository, "add", "--all")
		nativeGoGit(t, inputs, repository, "commit", "-qm", "committed "+operator+" fixture")
		snapshots = append(snapshots, nativeGoSnapshot{
			ProjectID: "native-source", SelectionKey: operator,
			GitDir: filepath.Join(repository, ".git"), CommitID: nativeGoGit(t, inputs, repository, "rev-parse", "HEAD"),
		})
	}
	if err := os.WriteFile(logic, []byte(strings.Replace(nativeGoLogicSysML, "EXPRESSION", "false", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	return repository, snapshots
}

func writeNativeGoFile(t *testing.T, root, relative, contents string, mode os.FileMode) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), mode); err != nil {
		t.Fatal(err)
	}
}

func nativeGoHostConfig(t *testing.T, inputs nativeGoInputs, root string, snapshots []nativeGoSnapshot) map[string]any {
	t.Helper()
	scratch := filepath.Join(root, "scratch")
	modules := filepath.Join(root, "modules")
	for _, directory := range []string{scratch, modules} {
		if err := os.MkdirAll(directory, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	caller := map[string]any{"ProjectId": "native-source", "PrincipalId": "native-agent", "Role": "agent"}
	goDigest := nativeGoReadFileHash(t, inputs.Go)
	return map[string]any{
		"Enabled": true, "Caller": caller, "ProfileID": "installed-codex",
		"RecordsPath": filepath.Join(root, "records.sqlite"), "ScratchParent": scratch,
		"GitExecutable": inputs.Git, "SysMLExecutable": inputs.SysML,
		"InvocationTimeout": int64(30 * time.Second), "Snapshots": snapshots,
		"GoModule": map[string]any{"Executable": inputs.Go, "SHA256": goDigest, "ScratchRoot": modules},
		"Policies": []any{nativeGoSourcePolicy(caller)},
	}
}

func nativeGoSourcePolicy(caller map[string]any) map[string]any {
	return map[string]any{
		"Caller": caller, "Operation": nativeGoTool, "PolicyRevision": "initial-approved",
		"Workflow": "NativeGo", "Step": "Generate", "RequiredTool": nativeGoTool,
		"RequiredStep": "Generate", "StepPermits": true,
	}
}

func nativeGoAddDesignPolicy(config map[string]any, permits bool) {
	policies := config["Policies"].([]any)
	base := policies[0].(map[string]any)
	policy := make(map[string]any, len(base))
	for key, value := range base {
		policy[key] = value
	}
	policy["Operation"] = nativeGoDesign
	policy["RequiredTool"] = nativeGoDesign
	policy["Workflow"] = "NativeDesign"
	policy["Step"] = "Design"
	policy["RequiredStep"] = "Design"
	policy["StepPermits"] = permits
	config["Policies"] = append(policies, policy)
}

func writeNativeGoConfig(t *testing.T, path string, host map[string]any, index any) {
	t.Helper()
	var config any = host
	if index != nil {
		config = map[string]any{"Host": host, "Index": index}
	}
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func nativeGoBuildSyseng(t *testing.T, inputs nativeGoInputs, output string, ldflags ...string) string {
	t.Helper()
	if override := os.Getenv("SYSENG_NATIVE_GO_BINARY"); override != "" && len(ldflags) == 0 {
		if !filepath.IsAbs(override) {
			t.Fatalf("SYSENG_NATIVE_GO_BINARY must be absolute: %q", override)
		}
		resolved, err := filepath.EvalSymlinks(override)
		if err != nil {
			t.Fatalf("resolve reviewed Syseng binary %q: %v", override, err)
		}
		return nativeGoRecordBinary(t, resolved, "reviewed-absolute-override")
	}
	args := []string{"build", "-mod=readonly", "-o", output}
	if len(ldflags) > 0 {
		args = append(args, "-ldflags", strings.Join(ldflags, " "))
	}
	args = append(args, "./src/Syseng/cmd/syseng")
	env := nativeGoTempEnv(filepath.Dir(output), nil)
	nativeGoRun(t, t.Context(), inputs.Repository, env, inputs.Go, args...)
	return nativeGoRecordBinary(t, output, "source-built-substitute")
}

func nativeGoEvidencePath(t *testing.T, name, fallback string) string {
	t.Helper()
	if directory := os.Getenv("SYSENG_NATIVE_GO_EVIDENCE_DIR"); directory != "" {
		absolute, err := filepath.Abs(directory)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(absolute, 0o700); err != nil {
			t.Fatal(err)
		}
		return filepath.Join(absolute, name)
	}
	return fallback
}

func nativeGoRecordBinary(t *testing.T, path, kind string) string {
	t.Helper()
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	digest := nativeGoReadFileHash(t, abs)
	record, err := json.Marshal(map[string]string{"path": abs, "sha256": digest, "mode": kind})
	if err != nil {
		t.Fatal(err)
	}
	if directory := os.Getenv("SYSENG_NATIVE_GO_EVIDENCE_DIR"); directory != "" {
		absolute, err := filepath.Abs(directory)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(absolute, 0o700); err != nil {
			t.Fatal(err)
		}
		file, err := os.CreateTemp(absolute, "nativego-binary-*.json")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(record); err != nil {
			_ = file.Close()
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("nativeGo binary mode=%s path=%s sha256=%s", kind, abs, digest)
	return abs
}

type nativeGoClient struct {
	command  *exec.Cmd
	stdin    io.WriteCloser
	logPath  string
	trace    *os.File
	lines    chan nativeGoLine
	stop     chan struct{}
	stopOnce sync.Once
	closed   sync.Once
	sequence int
}

type nativeGoLine struct {
	data []byte
	err  error
}

func startNativeGoHost(t *testing.T, binary string, root string, configPath string, extraEnv map[string]string) *nativeGoClient {
	return startNativeGoHostWithLog(t, binary, root, configPath, extraEnv, filepath.Base(root)+"-host.log")
}

func startNativeGoHostWithLog(t *testing.T, binary, root, configPath string, extraEnv map[string]string, logName string) *nativeGoClient {
	t.Helper()
	evidenceName := strings.NewReplacer("/", "-", " ", "-").Replace(t.Name()) + "-" + logName
	logPath := nativeGoEvidencePath(t, evidenceName, filepath.Join(root, "host.stderr"))
	traceName := strings.TrimSuffix(logName, "-host.log") + "-client.jsonl"
	tracePath := nativeGoEvidencePath(t, strings.NewReplacer("/", "-", " ", "-").Replace(t.Name())+"-"+traceName, filepath.Join(root, "client.jsonl"))
	log, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	trace, err := os.OpenFile(tracePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		_ = log.Close()
		t.Fatal(err)
	}
	command := exec.Command(binary, "host", "-config", configPath)
	command.Dir = root
	command.Env = nativeGoTempEnv(root, extraEnv)
	command.Stderr = log
	command.WaitDelay = 2 * time.Second
	stdout, err := command.StdoutPipe()
	if err != nil {
		_ = log.Close()
		_ = trace.Close()
		t.Fatal(err)
	}
	stdin, err := command.StdinPipe()
	if err != nil {
		_ = log.Close()
		_ = trace.Close()
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		_ = log.Close()
		_ = trace.Close()
		t.Fatalf("start synthetic native host: %v", err)
	}
	client := &nativeGoClient{command: command, stdin: stdin, logPath: logPath, trace: trace, lines: make(chan nativeGoLine, 64), stop: make(chan struct{})}
	go client.readLines(stdout)
	t.Cleanup(func() {
		if err := client.close(); err != nil {
			t.Errorf("close synthetic native host: %v", err)
		}
		if err := log.Close(); err != nil {
			t.Errorf("close native host log: %v", err)
		}
		if err := trace.Close(); err != nil {
			t.Errorf("close native host protocol trace: %v", err)
		}
	})
	return client
}

func (client *nativeGoClient) readLines(reader io.Reader) {
	buffered := bufio.NewReader(reader)
	for {
		line, err := buffered.ReadBytes('\n')
		select {
		case client.lines <- nativeGoLine{data: line, err: err}:
		case <-client.stop:
			return
		}
		if err != nil {
			return
		}
	}
}

func (client *nativeGoClient) send(method string, params any) error {
	frame, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
	if err != nil {
		return err
	}
	frame = append(frame, '\n')
	_, err = client.stdin.Write(frame)
	return err
}

func (client *nativeGoClient) request(method string, params any) (map[string]any, error) {
	client.sequence++
	requestID := client.sequence
	frame, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": requestID, "method": method, "params": params})
	if err != nil {
		return nil, err
	}
	frame = append(frame, '\n')
	if _, err := client.stdin.Write(frame); err != nil {
		return nil, err
	}
	deadline := time.NewTimer(45 * time.Second)
	defer deadline.Stop()
	for {
		select {
		case <-deadline.C:
			return nil, fmt.Errorf("native host timed out during %s", method)
		case <-client.stop:
			return nil, fmt.Errorf("native host closed during %s", method)
		case line := <-client.lines:
			if line.err != nil {
				details, _ := os.ReadFile(client.logPath)
				if len(line.data) != 0 {
					return nil, fmt.Errorf("native host ended with a partial JSON-RPC frame during %s: %v; frame=%q stderr=%s", method, line.err, line.data, details)
				}
				return nil, fmt.Errorf("native host exited during %s: %v; stderr=%s", method, line.err, details)
			}
			var response map[string]any
			if err := json.Unmarshal(bytes.TrimSpace(line.data), &response); err != nil {
				return nil, fmt.Errorf("invalid native host frame during %s: %w: %s", method, err, line.data)
			}
			id, hasID := response["id"]
			if !hasID || !nativeGoJSONIDEquals(id, requestID) {
				continue
			}
			if err := client.logResponse(method, response); err != nil {
				return nil, err
			}
			return response, nil
		}
	}
}

func (client *nativeGoClient) logResponse(method string, response map[string]any) error {
	data, err := json.Marshal(struct {
		Method   string         `json:"method"`
		Response map[string]any `json:"response"`
	}{Method: method, Response: response})
	if err != nil {
		return err
	}
	data = append(data, '\n')
	_, err = client.trace.Write(data)
	return err
}

func (client *nativeGoClient) initialize() (map[string]map[string]any, error) {
	initialization, err := client.request("initialize", map[string]any{
		"protocolVersion": "2025-11-25", "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "nativeGo-synthetic-test", "version": "1"},
	})
	if err != nil {
		return nil, err
	}
	initialized, ok := initialization["result"].(map[string]any)
	if !ok || initialized["protocolVersion"] != "2025-11-25" {
		return nil, fmt.Errorf("unexpected native host protocol initialization: %v", initialization)
	}
	if err := client.send("notifications/initialized", map[string]any{}); err != nil {
		return nil, err
	}
	response, err := client.request("tools/list", map[string]any{})
	if err != nil {
		return nil, err
	}
	result := response["result"].(map[string]any)
	tools := map[string]map[string]any{}
	for _, item := range result["tools"].([]any) {
		tool := item.(map[string]any)
		tools[tool["name"].(string)] = tool
	}
	return tools, nil
}

func (client *nativeGoClient) call(tool string, arguments map[string]any) (map[string]any, error) {
	response, err := client.request("tools/call", map[string]any{"name": tool, "arguments": arguments})
	if err != nil {
		return response, err
	}
	return response, nil
}

func (client *nativeGoClient) close() error {
	var result error
	client.closed.Do(func() {
		client.stopOnce.Do(func() { close(client.stop) })
		_ = client.stdin.Close()
		done := make(chan error, 1)
		go func() { done <- client.command.Wait() }()
		select {
		case result = <-done:
		case <-time.After(15 * time.Second):
			_ = client.command.Process.Signal(syscall.SIGTERM)
			select {
			case result = <-done:
			case <-time.After(10 * time.Second):
				_ = client.command.Process.Kill()
				result = <-done
			}
		}
	})
	return result
}

func nativeGoHostEvents(t *testing.T, path string) []map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var events []map[string]any
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "{") {
			continue
		}
		var event map[string]any
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatalf("malformed JSON host event: %v: %q", err, line)
		}
		events = append(events, event)
	}
	return events
}

func nativeGoMatchingObservation(events []map[string]any, attemptID string) (map[string]any, error) {
	if !nativeGoValidAttemptID(attemptID) {
		return nil, fmt.Errorf("expected attempt ID is missing or malformed: %q", attemptID)
	}
	var matches []map[string]any
	for _, event := range events {
		observation, ok := event["sysengObservation"].(map[string]any)
		candidate, valid := observation["attemptId"].(string)
		if ok && valid && nativeGoValidAttemptID(candidate) && candidate == attemptID {
			matches = append(matches, observation)
		}
	}
	if len(matches) != 1 {
		return nil, fmt.Errorf("expected one observation for attempt %q, got %d: %v", attemptID, len(matches), matches)
	}
	return matches[0], nil
}

func nativeGoValidAttemptID(value string) bool {
	var fields []string
	if err := json.Unmarshal([]byte(value), &fields); err != nil || len(fields) != 2 {
		return false
	}
	if strings.TrimSpace(fields[0]) == "" {
		return false
	}
	var number int64
	if len(fields[1]) > 0 && fields[1][0] == '"' {
		var id string
		return json.Unmarshal([]byte(fields[1]), &id) == nil && id != ""
	}
	return fields[1] != "null" && json.Unmarshal([]byte(fields[1]), &number) == nil
}

func TestNativeGoObservationPairingOracleControls(t *testing.T) {
	for _, bad := range []string{"", `["session",1]`, `[" ","1"]`, `["session","garbage"]`, `["session","null"]`} {
		events := []map[string]any{{"sysengObservation": map[string]any{"attemptId": bad}}}
		if _, err := nativeGoMatchingObservation(events, bad); err == nil {
			t.Fatalf("paired matching invalid attempt ID %q", bad)
		}
	}
	for _, control := range []struct {
		name    string
		events  []map[string]any
		wantErr bool
	}{
		{"one same attempt", []map[string]any{{"sysengObservation": map[string]any{"attemptId": `["session","1"]`}}}, false},
		{"missing ID", []map[string]any{{"sysengObservation": map[string]any{"decision": "passed"}}}, true},
		{"empty ID", []map[string]any{{"sysengObservation": map[string]any{"attemptId": ""}}}, true},
		{"malformed ID shape", []map[string]any{{"sysengObservation": map[string]any{"attemptId": `["session",1]`}}}, true},
		{"foreign ID", []map[string]any{{"sysengObservation": map[string]any{"attemptId": `["session","2"]`}}}, true},
		{"duplicate ID", []map[string]any{{"sysengObservation": map[string]any{"attemptId": `["session","1"]`}}, {"sysengObservation": map[string]any{"attemptId": `["session","1"]`}}}, true},
	} {
		t.Run(control.name, func(t *testing.T) {
			_, err := nativeGoMatchingObservation(control.events, `["session","1"]`)
			if (err != nil) != control.wantErr {
				t.Fatalf("matching observation error = %v, want error %t", err, control.wantErr)
			}
		})
	}
}

func nativeGoSQLiteTables(t *testing.T, path string) map[string][][]string {
	t.Helper()
	dsn := (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String() + "?mode=ro"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query("SELECT name FROM sqlite_schema WHERE type = 'table' ORDER BY name")
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		t.Fatal(err)
	}
	result := make(map[string][][]string, len(tables))
	for _, table := range tables {
		query := `SELECT * FROM "` + strings.ReplaceAll(table, `"`, `""`) + `"`
		items, err := db.Query(query)
		if err != nil {
			t.Fatal(err)
		}
		columns, err := items.Columns()
		if err != nil {
			t.Fatal(err)
		}
		result[table] = [][]string{}
		for items.Next() {
			values := make([]any, len(columns))
			pointers := make([]any, len(columns))
			for i := range values {
				pointers[i] = &values[i]
			}
			if err := items.Scan(pointers...); err != nil {
				t.Fatal(err)
			}
			row := make([]string, len(values))
			for i, value := range values {
				row[i] = fmt.Sprintf("%T:%v", value, value)
			}
			result[table] = append(result[table], row)
		}
		if err := errors.Join(items.Err(), items.Close()); err != nil {
			t.Fatal(err)
		}
		sort.Slice(result[table], func(i, j int) bool {
			return strings.Join(result[table][i], "\x00") < strings.Join(result[table][j], "\x00")
		})
	}
	return result
}

func nativeGoResponse(t *testing.T, frame map[string]any) map[string]any {
	t.Helper()
	if frame["error"] != nil {
		t.Fatalf("unexpected JSON-RPC error: %v", frame["error"])
	}
	result, ok := frame["result"].(map[string]any)
	if !ok {
		t.Fatalf("missing JSON-RPC result: %v", frame)
	}
	return result
}

func nativeGoNoReply(t *testing.T, frame map[string]any) {
	t.Helper()
	if err := nativeGoRefusalError(frame); err != nil {
		t.Fatal(err)
	}
}

func nativeGoRefusalError(frame map[string]any) error {
	if nativeGoTruthy(frame["error"]) {
		if result, ok := frame["result"].(map[string]any); ok && result["structuredContent"] != nil {
			return fmt.Errorf("error response also exposed structured content: %v", frame)
		}
		return nil
	}
	result, ok := frame["result"].(map[string]any)
	if !ok {
		return fmt.Errorf("missing refusal result: %v", frame)
	}
	if result["isError"] != true || result["structuredContent"] != nil {
		return fmt.Errorf("request was not refused without a reply: %v", frame)
	}
	return nil
}

func nativeGoTruthy(value any) bool {
	switch item := value.(type) {
	case nil:
		return false
	case bool:
		return item
	case string:
		return item != ""
	case float64:
		return item != 0
	case int:
		return item != 0
	case []any:
		return len(item) != 0
	case map[string]any:
		return len(item) != 0
	default:
		return true
	}
}

func TestNativeGoRefusalOracleControls(t *testing.T) {
	for _, control := range []struct {
		name    string
		frame   map[string]any
		wantErr bool
	}{
		{"top level error", map[string]any{"error": map[string]any{"message": "refused"}}, false},
		{"false top level error", map[string]any{"error": false}, true},
		{"empty top level error", map[string]any{"error": map[string]any{}}, true},
		{"true error flag", map[string]any{"result": map[string]any{"isError": true}}, false},
		{"false error flag", map[string]any{"result": map[string]any{"isError": false}}, true},
		{"missing error flag", map[string]any{"result": map[string]any{}}, true},
		{"structured success", map[string]any{"result": map[string]any{"isError": false, "structuredContent": map[string]any{"outcome": "question"}}}, true},
		{"top error with structured content", map[string]any{"error": map[string]any{"message": "refused"}, "result": map[string]any{"structuredContent": map[string]any{"outcome": "question"}}}, true},
	} {
		t.Run(control.name, func(t *testing.T) {
			if err := nativeGoRefusalError(control.frame); (err != nil) != control.wantErr {
				t.Fatalf("refusal oracle error = %v, want error %t", err, control.wantErr)
			}
		})
	}
}

func nativeGoResultContent(t *testing.T, frame map[string]any) map[string]any {
	t.Helper()
	result := nativeGoResponse(t, frame)
	if nativeGoTruthy(result["isError"]) {
		t.Fatalf("native tool returned an error result: %v", result)
	}
	structured, ok := result["structuredContent"].(map[string]any)
	if !ok {
		t.Fatalf("missing structuredContent: %v", frame)
	}
	content, ok := result["content"].([]any)
	if !ok || len(content) != 1 {
		t.Fatalf("expected one text content block: %v", result)
	}
	block := content[0].(map[string]any)
	if block["type"] != "text" {
		t.Fatalf("unexpected content type: %v", block)
	}
	var text map[string]any
	if err := json.Unmarshal([]byte(block["text"].(string)), &text); err != nil || !jsonEqual(text, structured) {
		t.Fatalf("content and structuredContent differ: %v %v %v", err, text, structured)
	}
	return structured
}

func nativeGoRecordTypes(t *testing.T, path string) []string {
	t.Helper()
	dsn := (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String() + "?mode=ro"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query("SELECT record_type FROM project_records ORDER BY record_type")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var types []string
	for rows.Next() {
		var recordType string
		if err := rows.Scan(&recordType); err != nil {
			t.Fatal(err)
		}
		types = append(types, recordType)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return types
}

func jsonEqual(left, right any) bool {
	a, aErr := json.Marshal(left)
	b, bErr := json.Marshal(right)
	return aErr == nil && bErr == nil && bytes.Equal(a, b)
}

func nativeGoJSONIDEquals(value any, wanted int) bool {
	switch number := value.(type) {
	case float64:
		return number == float64(wanted)
	case int:
		return number == wanted
	case json.Number:
		parsed, err := number.Float64()
		return err == nil && parsed == float64(wanted)
	default:
		return false
	}
}

func nativeGoRoot(t *testing.T, root string) string {
	t.Helper()
	abs, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func nativeGoPrivateRoot(t *testing.T, prefix string) string {
	t.Helper()
	root, err := os.MkdirTemp("/private/tmp", prefix)
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		_ = os.RemoveAll(root)
		t.Fatal(err)
	}
	if err := os.Chmod(canonical, 0o700); err != nil {
		_ = os.RemoveAll(root)
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(canonical) })
	return canonical
}

func nativeGoHash(data []byte) string {
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}
