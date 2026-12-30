//go:build syseng_codebasegraph && darwin && arm64 && cgo

package workerlaunch

/*
#include <errno.h>
#include <stdlib.h>
#include <sys/acl.h>

static int workerlaunch_no_acl(const char *path) {
	acl_t acl = acl_get_link_np(path, ACL_TYPE_EXTENDED);
	if (acl == NULL) return errno == ENOENT;
	acl_entry_t entry;
	int empty = acl_get_entry(acl, ACL_FIRST_ENTRY, &entry) == -1 && errno == EINVAL;
	acl_free(acl);
	return empty;
}
*/
import "C"

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const CodebaseGraphGitSHA256 = "5c5d6527325adcf024e229a9eb540cc0bdd21e1e23ce8f125cf3d8b3704e2659"

// Runtime paths match the system-linked Apple Git binary pinned by the adapter.
const readOnlyGitProfile = `
(version 1)
(deny default)
(import "system.sb")
(allow process-fork sysctl-read file-read-metadata)
(allow process-exec (literal (param "SYSENG_GIT_EXEC")))
(allow file-read*
  (literal (param "SYSENG_GIT_EXEC"))
  (subpath (param "SYSENG_GIT_DIR"))
  (literal "/dev/null")
  (literal "/usr/lib/libSystem.B.dylib")
  (literal "/usr/lib/libz.1.dylib")
  (subpath "/System/Library/Frameworks/CoreServices.framework")
  (subpath "/System/Library/Frameworks/CoreFoundation.framework")
  (literal "/usr/lib/libiconv.2.dylib"))
(allow file-map-executable
  (literal (param "SYSENG_GIT_EXEC"))
  (literal "/usr/lib/libSystem.B.dylib")
  (literal "/usr/lib/libz.1.dylib")
  (subpath "/System/Library/Frameworks/CoreServices.framework")
  (subpath "/System/Library/Frameworks/CoreFoundation.framework")
  (literal "/usr/lib/libiconv.2.dylib"))
(deny file-write* file-link)
(deny network*)
`

// RunReadOnlyGit executes one supported Git query inside a read-only repository sandbox.
func RunReadOnlyGit(ctx context.Context, executable, gitDir string, input io.Reader, arguments ...string) ([]byte, error) {
	if os.Geteuid() == 0 {
		return nil, errors.New("scoped Git worker cannot run as root")
	}
	return runReadOnlyGit(ctx, executable, gitDir, input, 0, arguments...)
}

func runReadOnlyGit(ctx context.Context, executable, gitDir string, input io.Reader, ownerUID uint32, arguments ...string) ([]byte, error) {
	if ctx == nil || ctx.Err() != nil {
		return nil, errors.New("scoped Git operation was cancelled")
	}
	if !filepath.IsAbs(executable) || !filepath.IsAbs(gitDir) {
		return nil, errors.New("scoped Git paths must be absolute")
	}
	before, err := validatePinnedGitExecutable(executable, ownerUID)
	if err != nil {
		return nil, fmt.Errorf("scoped Git executable is invalid: %w", err)
	}
	if err := validateScopedGitPath(gitDir, false); err != nil {
		return nil, fmt.Errorf("scoped Git repository is unavailable: %w", err)
	}
	if !validReadOnlyGitQuery(arguments, input != nil) {
		return nil, errors.New("unsupported read-only Git query")
	}
	const sandbox = "/usr/bin/sandbox-exec"
	if err := validateScopedGitPath(sandbox, true); err != nil {
		return nil, fmt.Errorf("macOS Git confinement is unavailable: %w", err)
	}
	args := []string{
		"-p", readOnlyGitProfile,
		"-D", "SYSENG_GIT_EXEC=" + executable,
		"-D", "SYSENG_GIT_DIR=" + gitDir,
		executable,
		"--no-replace-objects", "--no-lazy-fetch", "--no-optional-locks", "--literal-pathspecs", "--git-dir", gitDir,
	}
	args = append(args, arguments...)
	command := exec.CommandContext(ctx, sandbox, args...)
	command.Dir = "/"
	command.Env = []string{
		"PATH=" + filepath.Dir(executable), "LC_ALL=C", "TZ=UTC",
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0", "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=",
		"GIT_PAGER=cat", "PAGER=cat",
	}
	command.Stdin = input
	output, commandErr := command.Output()
	after, verifyErr := validatePinnedGitExecutable(executable, ownerUID)
	if verifyErr != nil {
		return nil, fmt.Errorf("scoped Git executable changed during worker execution: %w", verifyErr)
	}
	if !os.SameFile(before, after) {
		return nil, errors.New("scoped Git executable identity changed during worker execution")
	}
	if commandErr != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("scoped Git operation was cancelled: %w", ctx.Err())
		}
		var exitErr *exec.ExitError
		if errors.As(commandErr, &exitErr) && len(exitErr.Stderr) != 0 {
			return nil, fmt.Errorf("scoped Git %s failed: %w: %s", arguments[0], commandErr, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("scoped Git %s failed: %w", arguments[0], commandErr)
	}
	return output, nil
}

func validatePinnedGitExecutable(path string, ownerUID uint32) (os.FileInfo, error) {
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil || canonical != path {
		return nil, errors.New("Git executable path must be canonical and contain no symlink")
	}
	pathInfo, err := os.Lstat(path)
	if err != nil || !pathInfo.Mode().IsRegular() || pathInfo.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("Git executable is not a regular file")
	}
	stat, ok := pathInfo.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != ownerUID || stat.Nlink != 1 || pathInfo.Mode().Perm()&0o022 != 0 || !workerGitExecutableAccess(pathInfo, stat) || !workerNoACL(path) {
		return nil, errors.New("Git executable owner, ACL, mode, or link count is invalid")
	}
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, errors.New("Git executable cannot be opened safely")
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(pathInfo, opened) {
		return nil, errors.New("Git executable identity changed while opening")
	}
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return nil, errors.New("Git executable cannot be hashed")
	}
	if hex.EncodeToString(digest.Sum(nil)) != CodebaseGraphGitSHA256 {
		return nil, errors.New("Git executable does not match the reviewed pin")
	}
	current, err := os.Lstat(path)
	if err != nil || !os.SameFile(opened, current) {
		return nil, errors.New("Git executable identity changed while verifying its pin")
	}
	return opened, nil
}

func workerGitExecutableAccess(info os.FileInfo, stat *syscall.Stat_t) bool {
	mode := info.Mode().Perm()
	if uint32(os.Geteuid()) == stat.Uid {
		return mode&0o500 == 0o500
	}
	if uint32(os.Getegid()) == stat.Gid {
		return mode&0o050 == 0o050
	}
	return mode&0o005 == 0o005
}

func workerNoACL(path string) bool {
	pathCString := C.CString(path)
	defer C.free(unsafe.Pointer(pathCString))
	return C.workerlaunch_no_acl(pathCString) != 0
}

func validateScopedGitPath(path string, executable bool) error {
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil || canonical != path {
		return errors.New("path must be canonical and contain no symlink")
	}
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("path cannot be inspected")
	}
	if executable {
		if !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
			return errors.New("executable must be a regular executable file")
		}
		return nil
	}
	if !info.IsDir() {
		return errors.New("repository must be a directory")
	}
	return nil
}

func validReadOnlyGitQuery(arguments []string, hasInput bool) bool {
	if len(arguments) == 0 {
		return false
	}
	switch arguments[0] {
	case "rev-parse":
		return !hasInput && len(arguments) == 2 && (arguments[1] == "--show-object-format=storage" || arguments[1] == "--is-bare-repository")
	case "cat-file":
		if len(arguments) == 2 && arguments[1] == "--batch" {
			return hasInput
		}
		return !hasInput && len(arguments) == 3 && (arguments[1] == "-t" || arguments[1] == "-p" || arguments[1] == "blob")
	case "ls-tree":
		return !hasInput
	case "config":
		return !hasInput && len(arguments) == 3 && arguments[1] == "--get" && arguments[2] == "core.worktree"
	default:
		return false
	}
}
