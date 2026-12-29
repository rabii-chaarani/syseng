package tooling_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAstMetricsStopCleanLintIsSilent(t *testing.T) {
	if output := runHook(t, `echo "Lint passed"`); output != "" {
		t.Fatalf("clean lint output = %q, want empty", output)
	}
}

func TestAstMetricsStopLintFailureYieldsOneAdvisory(t *testing.T) {
	output := runHook(t, `printf 'diagnostics\nlevel=error msg="2 findings"\n\n' >&2
exit 1`)
	if message := advisoryMessage(t, output); message != "AST Metrics lint: 2 findings Run ast-metrics lint for details." {
		t.Fatalf("advisory = %q", message)
	}
}

func TestAstMetricsStopEmptyFailureStillYieldsAnAdvisory(t *testing.T) {
	if message := advisoryMessage(t, runHook(t, "exit 1")); !strings.Contains(message, "No lint output.") {
		t.Fatalf("advisory = %q, want no-output diagnostic", message)
	}
}

func TestAstMetricsStopOnlyImplementationChangesTriggerLintForCurrentTurn(t *testing.T) {
	root := t.TempDir()
	initGitRepository(t, root)

	source := filepath.Join(root, "src", "planning.go")
	if err := os.Mkdir(filepath.Dir(source), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("package planning\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	linter := filepath.Join(root, "ast-metrics")
	if err := os.WriteFile(linter, []byte("#!/bin/sh\necho run >> lint-calls\necho \"2 findings\" >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	env := environmentWith(os.Environ(), "PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	env = environmentWith(env, "TMPDIR", root)

	invoke := func(event, turn string) string {
		payload := fmt.Sprintf(`{"hook_event_name": %q, "session_id": "session", "turn_id": %q`, event, turn)
		if event == "Stop" {
			payload += `, "stop_hook_active": false`
		}
		return invokeHook(t, root, env, []byte(payload+"}"))
	}

	if output := invoke("UserPromptSubmit", "review"); output != "" {
		t.Fatalf("review prompt output = %q, want empty", output)
	}
	if err := os.Mkdir(filepath.Join(root, "model"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "model", "draft.sysml"), []byte("package Draft;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if output := invoke("Stop", "review"); output != "" {
		t.Fatalf("model-only change output = %q, want empty", output)
	}
	if _, err := os.Stat(filepath.Join(root, "lint-calls")); !os.IsNotExist(err) {
		t.Fatalf("lint ran for model-only change: stat error = %v", err)
	}

	if output := invoke("UserPromptSubmit", "implementation"); output != "" {
		t.Fatalf("implementation prompt output = %q, want empty", output)
	}
	if err := os.WriteFile(source, []byte("package planning\n\nconst ready = true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if output := invoke("UserPromptSubmit", "implementation"); output != "" {
		t.Fatalf("same-turn prompt output = %q, want empty", output)
	}
	if output := invoke("Stop", "different-turn"); output != "" {
		t.Fatalf("different-turn stop output = %q, want empty", output)
	}
	if message := advisoryMessage(t, invoke("Stop", "implementation")); !strings.Contains(message, "2 findings") {
		t.Fatalf("implementation stop advisory = %q", message)
	}
	calls, err := os.ReadFile(filepath.Join(root, "lint-calls"))
	if err != nil {
		t.Fatalf("read lint calls: %v", err)
	}
	if got := strings.Split(strings.TrimSpace(string(calls)), "\n"); len(got) != 1 || got[0] != "run" {
		t.Fatalf("lint calls = %q, want [run]", got)
	}
}

func runHook(t *testing.T, linter string) string {
	t.Helper()
	root := t.TempDir()
	initGitRepository(t, root)
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "nested")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "#!/bin/sh\n[ \"$PWD\" = " + shellQuote(resolvedRoot) + " ] || { printf 'wrong PWD: %s\\n' \"$PWD\" >&2; exit 99; }\n" + linter + "\n"
	if err := os.WriteFile(filepath.Join(root, "ast-metrics"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	env := environmentWith(os.Environ(), "PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	return invokeHook(t, nested, env, nil)
}

func invokeHook(t *testing.T, directory string, env []string, payload []byte) string {
	t.Helper()
	cmd := exec.Command("bash", hookPath(t))
	cmd.Dir = directory
	cmd.Env = env
	cmd.Stdin = bytes.NewReader(payload)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("run Stop hook: %v; stderr: %s", err, stderr.String())
	}
	return string(output)
}

func initGitRepository(t *testing.T, directory string) {
	t.Helper()
	cmd := exec.Command("git", "init", "-q", directory)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v; output: %s", err, output)
	}
}

func hookPath(t *testing.T) string {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source")
	}
	return filepath.Join(filepath.Dir(source), "..", "..", "scripts", "codex-ast-metrics-stop.sh")
}

func advisoryMessage(t *testing.T, output string) string {
	t.Helper()
	var response map[string]string
	if err := json.Unmarshal([]byte(output), &response); err != nil {
		t.Fatalf("parse advisory %q: %v", output, err)
	}
	if len(response) != 1 {
		t.Fatalf("advisory fields = %v, want only systemMessage", response)
	}
	message, ok := response["systemMessage"]
	if !ok {
		t.Fatalf("advisory fields = %v, want systemMessage", response)
	}
	return message
}

func environmentWith(env []string, key, value string) []string {
	prefix := key + "="
	result := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if !strings.HasPrefix(entry, prefix) {
			result = append(result, entry)
		}
	}
	return append(result, fmt.Sprintf("%s=%s", key, value))
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'"'"'`) + "'"
}
