//go:build syseng_codebasegraph && darwin && arm64 && cgo

package workerlaunch

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

const (
	codebaseGraphTestGit       = "/Library/Developer/CommandLineTools/usr/bin/git"
	codebaseGraphTestGitSHA256 = CodebaseGraphGitSHA256
)

func TestReadOnlyGitProfileHasNoHomebrewDependencies(t *testing.T) {
	if strings.Contains(readOnlyGitProfile, "/opt/homebrew/") {
		t.Fatal("read-only Git sandbox depends on user-owned Homebrew files")
	}
}

func TestRunReadOnlyGitUsesOnlyTheSealedRepository(t *testing.T) {
	info, err := os.Lstat(codebaseGraphTestGit)
	if err != nil {
		t.Fatalf("inspect installed Git: %v", err)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.Mode().IsRegular() || stat.Uid != 0 || stat.Nlink != 1 || info.Mode().Perm()&0o022 != 0 {
		t.Fatal("test Git must be a root-owned, single-link, non-writable regular file")
	}
	gitBytes, err := os.ReadFile(codebaseGraphTestGit)
	if err != nil {
		t.Fatalf("read installed Git: %v", err)
	}
	pin := sha256.Sum256(gitBytes)
	if hex.EncodeToString(pin[:]) != codebaseGraphTestGitSHA256 {
		t.Fatal("installed Git does not match the reviewed pin")
	}
	if os.Geteuid() == 0 {
		t.Fatal("Git confinement test must run as an unprivileged native user")
	}
	if _, err := os.Stat("/usr/bin/sandbox-exec"); err != nil {
		t.Fatalf("native worker confinement is unavailable: %v", err)
	}
	gitExecutable, err := filepath.EvalSymlinks(codebaseGraphTestGit)
	if err != nil {
		t.Fatalf("resolve installed Git: %v", err)
	}

	root := t.TempDir()
	t.Cleanup(func() {
		_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if entry.IsDir() {
				_ = os.Chmod(path, 0o700)
			}
			return nil
		})
	})
	worktree := filepath.Join(root, "worktree")
	gitSetup(t, root, "init", "--quiet", worktree)
	proof := []byte("sealed repository bytes\n")
	if err := os.WriteFile(filepath.Join(worktree, "proof.txt"), proof, 0o600); err != nil {
		t.Fatal(err)
	}
	gitSetup(t, root, "-C", worktree, "add", "proof.txt")
	gitSetup(t, root, "-C", worktree, "-c", "user.name=Syseng Test", "-c", "user.email=syseng-test@example.invalid", "commit", "--quiet", "-m", "seed")
	allowed := filepath.Join(root, "allowed.git")
	gitSetup(t, root, "clone", "--quiet", "--bare", worktree, allowed)
	commit := gitText(t, root, "--git-dir", allowed, "rev-parse", "HEAD")
	sealGitTree(t, allowed)

	blobID := gitText(t, root, "--git-dir", allowed, "rev-parse", commit+":proof.txt")
	batch := strings.NewReader(commit + ":proof.txt\n")
	outsideConfig := filepath.Join(root, "outside.gitconfig")
	if err := os.WriteFile(outsideConfig, []byte("[core]\n\tworktree = /outside/snapshot\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	withInclude := filepath.Join(root, "with-include.git")
	gitSetup(t, root, "clone", "--quiet", "--bare", worktree, withInclude)
	gitSetup(t, root, "--git-dir", withInclude, "config", "--file", filepath.Join(withInclude, "config"), "--add", "include.path", outsideConfig)
	sealGitTree(t, withInclude)

	t.Setenv("GIT_DIR", withInclude)
	t.Setenv("GIT_WORK_TREE", root)
	t.Setenv("GIT_OBJECT_DIRECTORY", filepath.Join(root, "missing-ambient-objects"))
	t.Setenv("GIT_ALTERNATE_OBJECT_DIRECTORIES", filepath.Join(root, "ambient-alternate-objects"))
	t.Setenv("GIT_NAMESPACE", "untrusted")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "")
	t.Setenv("GIT_CONFIG_GLOBAL", outsideConfig)
	t.Setenv("GIT_NO_LAZY_FETCH", "")
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")

	output, err := RunReadOnlyGit(context.Background(), gitExecutable, allowed, batch, "cat-file", "--batch")
	if err != nil {
		t.Fatalf("read registered snapshot through scoped worker: %v", err)
	}
	if !bytes.Equal(output, []byte(fmt.Sprintf("%s blob %d\n%s\n", blobID, len(proof), proof))) {
		t.Fatalf("sandboxed Git returned %q for the registered object", output)
	}

	out, err := RunReadOnlyGit(context.Background(), gitExecutable, withInclude, nil, "config", "--get", "core.worktree")
	if err == nil || bytes.Contains(out, []byte("/outside/snapshot")) {
		t.Fatalf("scoped worker read configuration outside its repository: output=%q err=%v", out, err)
	}
}

func TestReadOnlyGitRejectsExecutableChangedAfterItsPin(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Fatal("Git replacement test must run as an unprivileged native user")
	}
	root := t.TempDir()
	t.Cleanup(func() {
		_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err == nil && entry.IsDir() {
				_ = os.Chmod(path, 0o700)
			}
			return nil
		})
	})
	repository := filepath.Join(root, "snapshot.git")
	gitSetup(t, root, "init", "--bare", "--quiet", repository)
	image, err := os.ReadFile(codebaseGraphTestGit)
	if err != nil {
		t.Fatalf("read pinned Git image: %v", err)
	}
	imageHash := sha256.Sum256(image)
	if hex.EncodeToString(imageHash[:]) != codebaseGraphTestGitSHA256 {
		t.Fatal("test Git image does not match the reviewed pin")
	}
	executable := filepath.Join(root, "git")
	if err := os.WriteFile(executable, image, 0o500); err != nil {
		t.Fatal(err)
	}
	uid := uint32(os.Geteuid())
	output, err := runReadOnlyGit(context.Background(), executable, repository, nil, uid, "rev-parse", "--is-bare-repository")
	if err != nil || string(output) != "true\n" {
		t.Fatalf("pinned disposable Git did not execute through the worker boundary: output=%q err=%v", output, err)
	}

	if err := os.Chmod(executable, 0o700); err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(executable, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte{0}); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(executable, 0o500); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(executable, "--git-dir", repository, "rev-parse", "--is-bare-repository")
	cmd.Env = []string{"PATH=/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull}
	if output, err := cmd.Output(); err != nil || string(output) != "true\n" {
		t.Fatalf("changed disposable Git image is not executable: output=%q err=%v", output, err)
	}
	if output, err := runReadOnlyGit(context.Background(), executable, repository, nil, uid, "rev-parse", "--is-bare-repository"); err == nil || len(output) != 0 || !strings.Contains(strings.ToLower(err.Error()), "pin") {
		t.Fatalf("worker did not refuse the changed Git pin: output=%q err=%v", output, err)
	}
}

func gitSetup(t *testing.T, home string, args ...string) {
	t.Helper()
	cmd := exec.Command(codebaseGraphTestGit, args...)
	cmd.Env = []string{
		"PATH=/usr/bin:/bin", "HOME=" + home, "LC_ALL=C", "TZ=UTC",
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_TERMINAL_PROMPT=0",
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("prepare test Git fixture: %v: %s", err, output)
	}
}

func gitText(t *testing.T, home string, args ...string) string {
	t.Helper()
	cmd := exec.Command(codebaseGraphTestGit, args...)
	cmd.Env = []string{
		"PATH=/usr/bin:/bin", "HOME=" + home, "LC_ALL=C", "TZ=UTC",
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_TERMINAL_PROMPT=0",
	}
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("inspect test Git fixture: %v", err)
	}
	return strings.TrimSpace(string(output))
}

func sealGitTree(t *testing.T, root string) {
	t.Helper()
	var paths []string
	if err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return errors.New("test Git repository contains a symlink")
		}
		paths = append(paths, path)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for index := len(paths) - 1; index >= 0; index-- {
		info, err := os.Lstat(paths[index])
		if err != nil {
			t.Fatal(err)
		}
		mode := fs.FileMode(0o444)
		if info.IsDir() {
			mode = 0o555
		}
		if err := os.Chmod(paths[index], mode); err != nil {
			t.Fatal(err)
		}
	}
}

// os/exec starts the child's stdin copy after Start succeeds. Replacing
// the disposable image here exercises the post-execution check only.
type replaceGitOnBatchInput struct {
	current, replacement string
	replaced             bool
}

func (r *replaceGitOnBatchInput) Read(buf []byte) (int, error) {
	if r.replaced {
		return 0, io.EOF
	}
	if err := os.Rename(r.replacement, r.current); err != nil {
		return 0, err
	}
	r.replaced = true
	return copy(buf, "HEAD\n"), nil
}

func TestReadOnlyGitDiscardsOutputAfterImageChange(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "model.git")
	gitSetup(t, root, "init", "--quiet", "--bare", repo)
	git, err := os.ReadFile(codebaseGraphTestGit)
	if err != nil {
		t.Fatal(err)
	}
	r := &replaceGitOnBatchInput{current: filepath.Join(root, "git"), replacement: filepath.Join(root, "new")}
	for _, name := range []string{r.current, r.replacement} {
		if err = os.WriteFile(name, git, 0500); err != nil {
			t.Fatal(err)
		}
	}
	output, err := runReadOnlyGit(t.Context(), r.current, repo, r, uint32(os.Geteuid()), "cat-file", "--batch")
	if !r.replaced || err == nil || !strings.Contains(err.Error(), "identity changed during worker execution") || len(output) != 0 {
		t.Fatalf("post-launch change was not rejected: replaced=%v result=%q err=%v", r.replaced, output, err)
	}
}
