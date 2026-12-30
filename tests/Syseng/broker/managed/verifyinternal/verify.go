//go:build darwin && arm64

package verifyinternal

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
)

const PinnedCommit = "9321292cea1465f13df0dedb8ce00f8c04e05b57"

type OverlaySpec struct {
	Replace map[string]string
}

func Root() (string, error) {
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("cannot locate managed verification source")
	}
	source, err := filepath.Abs(source)
	if err != nil {
		return "", err
	}
	return filepath.Clean(filepath.Join(filepath.Dir(source), "../../../../../")), nil
}

func ManagedDir(root string) string {
	return filepath.Join(root, "tests", "Syseng", "broker", "managed")
}

func ResolveGitDir(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	resolved, err = filepath.Abs(resolved)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("Git directory is not a directory: %s", resolved)
	}
	return resolved, nil
}

var ErrTarget = errors.New("requires Darwin arm64")

func RequireDarwinARM64() error {
	result, err := exec.Command("go", "env", "GOOS", "GOARCH").Output()
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(result)) != "darwin\narm64" &&
		strings.TrimSpace(string(result)) != "darwin arm64" {
		return ErrTarget
	}
	return nil
}

func RequirePinnedCommit(gitDir string) error {
	command := exec.Command("/opt/homebrew/bin/git", "--no-replace-objects", "--no-lazy-fetch",
		"--git-dir", gitDir, "cat-file", "-e", PinnedCommit+"^{commit}")
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("required codebaseGraph commit is unavailable: %s", strings.TrimSpace(string(output)))
	}
	return nil
}

func PrivateUmask() func() {
	// SQLite creates private test stores only while the runner process is active.
	previous := syscall.Umask(0o077)
	return func() { syscall.Umask(previous) }
}

func Overlay(root, managed string, fixtures ...string) OverlaySpec {
	replacements := make(map[string]string, len(fixtures))
	for _, fixture := range fixtures {
		folder := filepath.Join(root, "src", "Syseng", "broker")
		if fixture == "provision_records" {
			folder = filepath.Join(folder, "projectRecords")
		}
		replacements[filepath.Join(folder, fixture+"_test.go")] =
			filepath.Join(managed, fixture+".go.txt")
	}
	return OverlaySpec{Replace: replacements}
}

func WriteOverlay(path string, overlay OverlaySpec) error {
	data, err := json.Marshal(overlay)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func Environment(base []string, updates map[string]string) []string {
	result := make([]string, 0, len(base)+len(updates))
	for _, entry := range base {
		key, _, _ := strings.Cut(entry, "=")
		if _, replaced := updates[key]; !replaced {
			result = append(result, entry)
		}
	}
	keys := make([]string, 0, len(updates))
	for key := range updates {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		result = append(result, key+"="+updates[key])
	}
	return result
}
