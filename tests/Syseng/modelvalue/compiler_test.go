package modelvalue_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

const compilerTimeout = 120 * time.Second

type compilerObservation struct {
	Identity string `json:"identity"`
	Source   string `json:"source"`
}

func TestGeneratedExpressionMatchesNativeCalculation(t *testing.T) {
	root := repositoryRoot(t)
	temporary := t.TempDir()
	source := filepath.Join(temporary, "model.sysml")
	model, err := os.ReadFile(filepath.Join("testdata", "ExpressionFixture.sysml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, model, 0600); err != nil {
		t.Fatal(err)
	}

	sysml := executable(t, "SYSML", "sysml")
	output, err := execute(t, sysml, temporary, nil, "-quiet", "-no-record-cache", "-e", "ExpressionFixture::EntryPoint()", source)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := nativeResult(output)
	if err != nil || expected != "notenote" {
		t.Fatalf("native calculation got %q: %v", expected, err)
	}

	python := executable(t, "PYTHON", "python3")
	observer := filepath.Join(root, "tests", "Syseng", "modelvalue", "compiler_observation.py")
	pythonEnv := replaceEnvironment(os.Environ(), "PYTHONDONTWRITEBYTECODE", "1")
	data, err := executeContext(t, t.Context(), python, root, pythonEnv, observer, source)
	if err != nil {
		t.Fatal(err)
	}
	var observed compilerObservation
	if err := json.Unmarshal([]byte(data), &observed); err != nil {
		t.Fatalf("invalid compiler observation: %v\n%s", err, data)
	}
	if observed.Identity == "" || observed.Source == "" {
		t.Fatal("compiler returned no expression identity or Go source")
	}

	declarations := filepath.Join(temporary, "expressions.go")
	goSource := "package generated\n\nimport \"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue\"\n\n" + observed.Source
	if err := os.WriteFile(declarations, []byte(goSource), 0600); err != nil {
		t.Fatal(err)
	}
	testSource := fmt.Sprintf("package generated\n\nimport \"testing\"\n\nfunc TestNativeParity(t *testing.T) {\n got, err := modelExpressions[%s](nil)\n if err != nil || got != %s { t.Fatalf(\"generated calculation got %%v, %%v\", got, err) }\n}\n", strconv.Quote(observed.Identity), strconv.Quote(expected))
	testFile := filepath.Join(temporary, "expressions_test.go")
	if err := os.WriteFile(testFile, []byte(testSource), 0600); err != nil {
		t.Fatal(err)
	}
	goCommand := executable(t, "GO", "go")
	env := replaceEnvironment(os.Environ(), "CGO_ENABLED", "0")
	env = replaceEnvironment(env, "PATH", "")
	stdout, err := executeContext(t, t.Context(), goCommand, root, env, "test", "-count=1", declarations, testFile)
	if err != nil {
		t.Fatalf("generated Go failed: %v\n%s", err, stdout)
	}
}

func nativeResult(output string) (string, error) {
	index := strings.LastIndex(output, " = ")
	if index < 0 {
		return "", fmt.Errorf("OpenSysML returned no calculation result: %s", output)
	}
	var values []string
	if err := json.Unmarshal([]byte(strings.TrimSpace(output[index+3:])), &values); err != nil {
		return "", err
	}
	if len(values) != 1 {
		return "", fmt.Errorf("expected one native result, got %d", len(values))
	}
	return values[0], nil
}

func TestNativeResultRejectsMalformedOutput(t *testing.T) {
	for _, output := range []string{"no assignment", "EntryPoint() = invalid", "EntryPoint() = []", `EntryPoint() = ["first", "second"]`} {
		t.Run(output, func(t *testing.T) {
			if _, err := nativeResult(output); err == nil {
				t.Fatalf("accepted malformed result %q", output)
			}
		})
	}
}

func execute(t *testing.T, executable, directory string, env []string, args ...string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), compilerTimeout)
	defer cancel()
	stdout, err := executeContext(t, ctx, executable, directory, env, args...)
	if ctx.Err() == context.DeadlineExceeded {
		return stdout, fmt.Errorf("%s exceeded %s", executable, compilerTimeout)
	}
	return stdout, err
}

func executeContext(t *testing.T, ctx context.Context, executable, directory string, env []string, args ...string) (string, error) {
	t.Helper()
	command := exec.CommandContext(ctx, executable, args...)
	command.Dir = directory
	if env != nil {
		command.Env = env
	}
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return stdout.String(), fmt.Errorf("%s: %w", executable, ctx.Err())
		}
		return stdout.String(), fmt.Errorf("%s: %w: %s", executable, err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func executable(t *testing.T, envName, fallback string) string {
	t.Helper()
	if value := os.Getenv(envName); value != "" {
		return value
	}
	path, err := exec.LookPath(fallback)
	if err != nil {
		t.Fatalf("%s is required: %v", fallback, err)
	}
	return path
}

func replaceEnvironment(env []string, name, value string) []string {
	prefix := name + "="
	result := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if !strings.HasPrefix(entry, prefix) {
			result = append(result, entry)
		}
	}
	return append(result, prefix+value)
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}
