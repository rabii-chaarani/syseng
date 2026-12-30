//go:build darwin && arm64

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if len(os.Args) != 2 || os.Args[1] != "--synthetic-peer" || os.Getenv("SYSENG_EXAM_HELPER") != "1" {
		os.Exit(m.Run())
	}
	if err := fakeCodexAppServer(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

func TestCLIArgumentsAreRequiredAndHelpIsOffline(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := runCLI(nil, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), "--codex, --binary, --config, --git-dir, --scope, --commit") {
		t.Fatalf("required arguments returned %d: %s", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := runCLI([]string{"--help"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "Exercise the deployed UC14 tools") || stderr.Len() != 0 {
		t.Fatalf("help returned %d: %s %s", code, stdout.String(), stderr.String())
	}
}

func TestExaminationGitCitationAndCodexRestart(t *testing.T) {
	for _, mode := range []string{"normal", "tools-list"} {
		t.Run(mode, func(t *testing.T) {
			args, marker := fakeArguments(t, mode)
			var stdout, stderr strings.Builder
			if code := runCLI(argumentsFor(args), &stdout, &stderr); code != 0 {
				t.Fatalf("examination failed with %d: %s\n%s", code, stderr.String(), stdout.String())
			}
			for _, expected := range []string{"Scoped Git citations verified 1", "After Codex restart ['failed', 'passed', 'passed']"} {
				if !strings.Contains(stdout.String(), expected) {
					t.Errorf("missing output %q in %s", expected, stdout.String())
				}
			}
			if strings.Count(stdout.String(), "Codex discovered ") != 2 {
				t.Fatal("missing tool discovery after restart")
			}
			if count := markerCount(t, marker); count != 2 {
				t.Fatalf("Codex sessions %d, want 2 restarts", count)
			}
		})
	}
}

func TestExaminationFailuresStayOffline(t *testing.T) {
	for _, test := range []struct {
		mode         string
		message      string
		wantSessions int
	}{{"missing-tools", "missing UC14 tools", 1}, {"lost-after-restart", "missing UC14 tools", 2}, {"missing-receipts", "missing examination", 2}, {"missing-server", "SysEng did not start", 1}, {"bad-citation", "citation claim does not match", 1}, {"rpc-error", "synthetic app-server failure", 1}, {"null-error", "Codex mcpServerStatus/list error", 1}, {"bad-receipts", "invalid receipt", 2}} {
		t.Run(test.mode, func(t *testing.T) {
			args, marker := fakeArguments(t, test.mode)
			var stdout, stderr strings.Builder
			if code := runCLI(argumentsFor(args), &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), test.message) {
				t.Fatalf("failure %s returned %d: %s", test.mode, code, stderr.String())
			}
			if count := markerCount(t, marker); count != test.wantSessions {
				t.Fatalf("Codex sessions %d, want %d", count, test.wantSessions)
			}
		})
	}
}

func fakeArguments(t *testing.T, mode string) (cliArguments, string) {
	t.Helper()
	root := t.TempDir()
	repository := filepath.Join(root, "repo")
	if err := os.MkdirAll(filepath.Join(repository, "cli"), 0o700); err != nil {
		t.Fatal(err)
	}
	greeting, err := os.ReadFile(filepath.Join("testdata", "greeting.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repository, "cli", "greeting.go"), greeting, 0o600); err != nil {
		t.Fatal(err)
	}
	commit := makeGitCommit(t, repository)
	marker := filepath.Join(root, "sessions")
	codex := makeFakeCodex(t, mode, commit, "cli", marker)
	binary := filepath.Join(root, "synthetic-host")
	config := filepath.Join(root, "synthetic-host.toml")
	if err := os.WriteFile(binary, []byte("offline host placeholder\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte("synthetic host config\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return cliArguments{codex: codex, binary: binary, config: config, gitDir: filepath.Join(repository, ".git"), scope: "cli", commit: commit}, marker
}

func makeGitCommit(t *testing.T, repository string) string {
	t.Helper()
	git := "/opt/homebrew/bin/git"
	gitEnv := []string{"PATH=/opt/homebrew/bin:/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_TERMINAL_PROMPT=0", "GIT_NO_LAZY_FETCH=1", "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C", "TZ=UTC"}
	run := func(args ...string) string {
		command := exec.Command(git, args...)
		command.Dir = repository
		command.Env = gitEnv
		output, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
		}
		return strings.TrimSpace(string(output))
	}
	run("init", "-q", "--initial-branch=main")
	run("config", "user.name", "Synthetic examination")
	run("config", "user.email", "synthetic@example.invalid")
	run("add", "cli/greeting.go")
	run("commit", "-qm", "synthetic committed greeting")
	return run("rev-parse", "HEAD")
}

func makeFakeCodex(t *testing.T, mode, commit, scope, marker string) string {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	wrapper := filepath.Join(t.TempDir(), "codex")
	script := "#!/bin/sh\n" +
		"export SYSENG_EXAM_HELPER=1\n" +
		"export SYSENG_EXAM_MODE=" + shellQuote(mode) + "\n" +
		"export SYSENG_EXAM_COMMIT=" + shellQuote(commit) + "\n" +
		"export SYSENG_EXAM_SCOPE=" + shellQuote(scope) + "\n" +
		"export SYSENG_EXAM_MARKER=" + shellQuote(marker) + "\n" +
		"exec " + shellQuote(executable) + " --synthetic-peer\n"
	if err := os.WriteFile(wrapper, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return wrapper
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

func argumentsFor(args cliArguments) []string {
	return []string{"--codex", args.codex, "--binary", args.binary, "--config", args.config,
		"--git-dir", args.gitDir, "--scope", args.scope, "--commit", args.commit}
}

func markerCount(t *testing.T, marker string) int {
	t.Helper()
	data, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	count, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	return count
}

func fakeCodexAppServer() error {
	home := os.Getenv("CODEX_HOME")
	if home != os.Getenv("HOME") || filepath.Dir(home) != "/private/tmp" || os.Getenv("SYSENG_EXAM_MARKER") == "" {
		return fmt.Errorf("missing temporary CODEX_HOME")
	}
	statePath := filepath.Join(home, "fake-session-count")
	count := 0
	if data, err := os.ReadFile(statePath); err == nil {
		count, _ = strconv.Atoi(strings.TrimSpace(string(data)))
	}
	count++
	if err := os.WriteFile(statePath, []byte(strconv.Itoa(count)), 0o600); err != nil {
		return err
	}
	if marker := os.Getenv("SYSENG_EXAM_MARKER"); marker != "" {
		if err := os.WriteFile(marker, []byte(strconv.Itoa(count)), 0o600); err != nil {
			return err
		}
	}
	mode := os.Getenv("SYSENG_EXAM_MODE")
	commit, scope := os.Getenv("SYSENG_EXAM_COMMIT"), os.Getenv("SYSENG_EXAM_SCOPE")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 4096), 4<<20)
	encoder := json.NewEncoder(os.Stdout)
	for scanner.Scan() {
		var request fakeRequest
		if err := json.Unmarshal(scanner.Bytes(), &request); err != nil {
			return err
		}
		if len(request.ID) == 0 || string(request.ID) == "null" {
			continue
		}
		if mode == "null-error" && request.Method == "mcpServerStatus/list" {
			if err := encoder.Encode(map[string]any{"id": request.ID, "error": nil}); err != nil {
				return err
			}
			continue
		}
		result, rpcError := fakeCodexResponse(mode, count, request, commit, scope)
		response := map[string]any{"id": request.ID}
		if rpcError != nil {
			response["error"] = map[string]any{"message": rpcError.Error()}
		} else {
			response["result"] = result
		}
		if err := encoder.Encode(response); err != nil {
			return err
		}
	}
	return scanner.Err()
}

type fakeRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params map[string]any  `json:"params"`
}

func fakeCodexResponse(mode string, session int, request fakeRequest, commit, scope string) (any, error) {
	thread := fmt.Sprintf("synthetic-thread-%d", session)
	if request.Method == "mcpServerStatus/list" || request.Method == "mcpServer/tool/call" {
		if request.Params["threadId"] != thread {
			return nil, fmt.Errorf("foreign thread")
		}
	}
	switch request.Method {
	case "initialize":
		return map[string]any{"serverInfo": map[string]any{"name": "synthetic-codex", "version": "1"}, "capabilities": map[string]any{}}, nil
	case "thread/start":
		if request.Params["cwd"] != os.Getenv("CODEX_HOME") || request.Params["ephemeral"] != true || request.Params["approvalPolicy"] != "never" || request.Params["sandbox"] != "read-only" {
			return nil, fmt.Errorf("expected isolated read-only thread")
		}
		return map[string]any{"thread": map[string]any{"id": fmt.Sprintf("synthetic-thread-%d", session)}}, nil
	case "mcpServerStatus/list":
		tools := map[string]any{examineTool: map[string]any{}, validateTool: map[string]any{}}
		if mode == "missing-tools" || mode == "lost-after-restart" && session == 2 {
			delete(tools, validateTool)
		}
		if mode == "missing-server" {
			return map[string]any{"data": []any{map[string]any{"name": "other", "tools": tools}}}, nil
		}
		if mode == "tools-list" {
			list := []any{examineTool, validateTool}
			if mode == "missing-tools" {
				list = []any{examineTool}
			}
			return map[string]any{"data": []any{map[string]any{"name": "syseng", "tools": list}}}, nil
		}
		return map[string]any{"data": []any{map[string]any{"name": "syseng", "tools": tools}}}, nil
	case "mcpServer/tool/call":
		if mode == "rpc-error" {
			return nil, fmt.Errorf("synthetic app-server failure")
		}
		var id int
		if err := json.Unmarshal(request.ID, &id); err != nil {
			return nil, err
		}
		arguments, _ := request.Params["arguments"].(map[string]any)
		tool := stringValue(request.Params["tool"])
		if request.Params["server"] != "syseng" {
			return nil, fmt.Errorf("wrong server")
		}
		if session == 1 && tool == examineTool {
			expectedPin, expectedScope := commit, scope
			if id == 4 {
				expectedPin = "missing"
			} else if id == 5 {
				expectedScope = "outside"
			}
			if !reflect.DeepEqual(arguments, map[string]any{"repository": map[string]any{"snapshotKey": expectedPin}, "scope": expectedScope}) {
				return nil, fmt.Errorf("unexpected examination arguments")
			}
			switch id {
			case 4:
				return map[string]any{"isError": false, "structuredContent": map[string]any{"clarification": "snapshot unavailable"}}, nil
			case 5:
				return map[string]any{"isError": false, "structuredContent": map[string]any{"clarification": "scope unavailable"}}, nil
			case 6:
				claim := "strings"
				if mode == "bad-citation" {
					claim = "not-in-line"
				}
				citation := fmt.Sprintf("%s:cli/greeting.go:3 %s", commit, claim)
				return map[string]any{"isError": false, "structuredContent": map[string]any{
					"snapshotId": commit, "scope": scope, "citedEvidence": []any{citation}, "gaps": []any{"reviewed boundary"}, "examinationId": "synthetic-examination",
				}}, nil
			}
		}
		if session == 2 && tool == validateTool {
			expectedID := "synthetic-examination"
			if id == 4 {
				expectedID = "missing"
			}
			expectedDrafts := []any{"package Pilot { part p : MissingPilotType; }", "package Pilot { part def Command; }", "package Pilot { part def Command; }"}
			if !reflect.DeepEqual(arguments, map[string]any{"examinationId": expectedID, "drafts": expectedDrafts}) {
				return nil, fmt.Errorf("unexpected retained examination or drafts")
			}
			if mode == "missing-receipts" && id == 4 {
				return map[string]any{"isError": false, "structuredContent": map[string]any{"clarification": "missing"}}, nil
			}
			if id == 4 {
				return map[string]any{"isError": false, "structuredContent": map[string]any{"receipts": []any{}, "clarification": "examination unavailable"}}, nil
			}
			drafts, _ := arguments["drafts"].([]any)
			statuses := []string{"failed", "passed", "passed"}
			if mode == "bad-receipts" {
				statuses[0] = "passed"
			}
			rows := make([]any, len(drafts))
			for index, draft := range drafts {
				findings := []any{}
				if index == 0 {
					findings = []any{"MissingPilotType"}
				}
				rows[index] = map[string]any{"contents": draft, "status": statuses[index], "findings": findings}
			}
			return map[string]any{"isError": false, "structuredContent": map[string]any{"receipts": rows}}, nil
		}
		return nil, fmt.Errorf("unexpected synthetic tool call session=%d tool=%s id=%d", session, tool, id)
	default:
		return nil, fmt.Errorf("unexpected method %s", request.Method)
	}
}

func TestInvalidResponseLine(t *testing.T) {
	if truthy(float64(0)) || !truthy("refused") {
		t.Fatal("invalid error or clarification handling")
	}
	for _, line := range []string{"{} {}\n", "null\n", "{\"id\":1,\"result\":\"\xff\"}\n"} {
		s := appServer{responses: make(chan rpcRead, 2)}
		s.readResponses(strings.NewReader(line))
		if r, ok := <-s.responses; !ok || r.err == nil {
			t.Fatal(line)
		}
	}
}
