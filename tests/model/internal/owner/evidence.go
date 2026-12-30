// Package owner checks reviewed operation and callback evidence in isolated broker runs.
package owner

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/rabii-chaarani/syseng/tests/model/internal/coverage"
)

const (
	module  = "github.com/rabii-chaarani/syseng/"
	broker  = "src/Syseng/broker"
	design  = broker + "/designControl"
	records = broker + "/projectRecords"
	native  = "tests/Syseng/broker/gateway/UC15"
)

func hash(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }
func requirePass(text, pkg, name string) error {
	passes := 0
	for line := range strings.Lines(text) {
		var event map[string]any
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			return err
		}
		if event["Package"] == nil {
			return errors.New("missing package in owner event")
		}
		if event["Package"] != pkg || event["Test"] != name {
			continue
		}
		switch event["Action"] {
		case "pass":
			passes++
		case "skip", "fail", nil:
			return fmt.Errorf("Expected exactly one pass for %s/%s", pkg, name)
		}
	}
	if passes != 1 {
		return fmt.Errorf("Expected exactly one pass for %s/%s", pkg, name)
	}
	return nil
}

func hits(profile, path string, line, col int) (int, error) {
	lines := strings.Split(strings.TrimSuffix(profile, "\n"), "\n")
	if lines[0] != "mode: count" {
		return 0, errors.New("Expected a Go count profile")
	}
	counts, err := coverage.Counts(lines, path, []int{line, col})
	if err != nil {
		return 0, err
	}
	if len(counts) != 1 || counts[0] < 1 {
		return 0, fmt.Errorf("No unique executed block at %s:(%d, %d)", path, line, col)
	}
	return counts[0], nil
}
func checked(root, name string) ([]byte, error) {
	path := filepath.Join(root, name)
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	if path != resolved {
		return nil, fmt.Errorf("Unexpected link in owner inputs: %s", name)
	}
	return os.ReadFile(path)
}
func pinned(root, name, pin string) ([]byte, error) {
	b, err := checked(root, name)
	if err != nil {
		return nil, err
	}
	if hash(b) != pin {
		return nil, fmt.Errorf("Changed owner evidence input: %s", name)
	}
	return b, nil
}
func overlay(root string) (map[string]string, error) {
	paths := map[string]string{}
	for name, pin := range map[string]string{
		"initializer": "89e3d1e804badc7028f252a5fc5b69266a2303737ceffeceb0876de6fd0e9510",
		"controls":    "a878f09b7803a1be759bbb2a2c18018f031614eb5090aa6fc963057f0f4c0b3b",
	} {
		file := "tests/Syseng/broker/managed/" + name + ".go.txt"
		if _, err := pinned(root, file, pin); err != nil {
			return nil, err
		}
		paths[filepath.Join(root, broker, name+"_test.go")] = filepath.Join(root, file)
	}
	return paths, nil
}

type Runner struct {
	Root, Go, SysML, Revision string
	start                     func(context.Context, []string, []string) (string, error)
}

func (r Runner) runCase(parent context.Context, pkg, test string, owners []string, replacements map[string]string) (string, error) {
	dir, err := os.MkdirTemp("", "syseng-owner-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	profile := filepath.Join(dir, "run.cover")
	pattern := "^" + strings.ReplaceAll(test, "/", "$/^") + "$"
	args := []string{"test", "-mod=readonly", "-count=1", "-json", "-covermode=count", "-coverprofile=" + profile, "-coverpkg=./" + strings.Join(owners, ",./"), "-run", pattern}
	if len(replacements) > 0 {
		path := filepath.Join(dir, "managed.json")
		b, err := json.Marshal(map[string]any{"Replace": replacements})
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(path, b, 0600); err != nil {
			return "", err
		}
		args = append(args, "-overlay", path)
	}
	args = append(args, "./"+pkg)
	env := []string{"TMPDIR=/private/tmp"}
	for _, v := range os.Environ() {
		if strings.HasPrefix(v, "TMPDIR=") || r.SysML != "" && strings.HasPrefix(v, "PATH=") {
			continue
		}
		env = append(env, v)
	}
	if r.SysML != "" {
		if err := os.Symlink(r.SysML, filepath.Join(dir, "sysml")); err != nil {
			return "", err
		}
		path := os.Getenv("PATH")
		if path == "" {
			path = "/bin:/usr/bin"
		}
		env = append(env, "PATH="+dir+string(os.PathListSeparator)+path)
	}
	ctx, cancel := context.WithTimeout(parent, 360*time.Second)
	defer cancel()
	if r.start != nil {
		return r.start(ctx, args, env)
	}
	cmd := exec.CommandContext(ctx, r.Go, args...)
	cmd.Dir = r.Root
	cmd.Env = env
	cmd.WaitDelay = 2 * time.Second
	var diag strings.Builder
	cmd.Stderr = &diag
	b, err := cmd.Output()
	if err != nil {
		detail := diag.String()
		if detail == "" {
			detail = string(b[max(0, len(b)-1200):])
		}
		return "", fmt.Errorf("Owner test failed: %s\n%s", test, detail)
	}
	if err := requirePass(string(b), module+pkg, test); err != nil {
		return "", err
	}
	data, err := os.ReadFile(profile)
	return string(data), err
}

type Proof struct {
	File      string `json:"file"`
	Source    string `json:"source"`
	Line      int    `json:"line"`
	Statement string `json:"statement"`
	BlockHits int    `json:"blockHits"`
	Model     string `json:"model,omitempty"`
	Test      string `json:"test,omitempty"`
	Profile   string `json:"profile,omitempty"`
}

func column(line string) int { return len(line) - len(strings.TrimLeft(line, " \t")) + 1 }
func operation(root, profile, file, statement string) (Proof, error) {
	path := broker + "/" + file
	data, err := checked(root, path)
	if err != nil {
		return Proof{}, err
	}
	lines := strings.Split(string(data), "\n")
	want := strings.Split(statement, "\n")
	var found []int
candidate:
	for i := len(want); i <= len(lines); i++ {
		for j, line := range lines[i-len(want) : i] {
			if strings.TrimSpace(line) != want[j] {
				continue candidate
			}
		}
		found = append(found, i)
	}
	if len(found) != 1 {
		return Proof{}, fmt.Errorf("Expected one reviewed operation in %s: %s", path, statement)
	}
	n := found[0]
	count, err := hits(profile, module+path, n, column(lines[n-1]))
	if err != nil {
		return Proof{}, err
	}
	return Proof{File: path, Source: hash(data), Line: n, Statement: statement, BlockHits: count}, nil
}
