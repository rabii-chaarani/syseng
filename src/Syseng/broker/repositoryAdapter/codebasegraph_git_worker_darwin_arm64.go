//go:build syseng_codebasegraph && darwin && arm64 && cgo

package repositoryAdapter

/*
#include <errno.h>
#include <stdlib.h>
#include <sys/acl.h>

static int codebasegraph_no_acl(const char *path) {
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
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/workerlaunch"
)

const (
	codebaseGraphGitExecutable = "/private/var/db/syseng-codebasegraph-install/git"
	codebaseGraphGitSHA256     = workerlaunch.CodebaseGraphGitSHA256
	codebaseGraphGitDir        = "/private/var/db/syseng-codebasegraph-needs/model.git"
	codebaseGraphNeedsDir      = "/private/var/db/syseng-codebasegraph-needs"
	codebaseGraphScratch       = "/private/var/db/syseng-codebasegraph-needs/scratch"
	codebaseGraphProject       = "codebaseGraph"
	codebaseGraphBaseCommit    = "9321292cea1465f13df0dedb8ce00f8c04e05b57"
)

// NewCodebaseGraphReader opens only the installed, read-only historical base for the pilot.
func NewCodebaseGraphReader() (*ImmutableGitReader, error) {
	if os.Geteuid() != 461 || os.Getegid() != 461 {
		return nil, errors.New("codebaseGraph Git reader requires the dedicated broker identity")
	}
	if err := validateCodebaseGraphInstallation(); err != nil {
		return nil, err
	}
	command := func(ctx context.Context, executable, gitDir string, input io.Reader, arguments ...string) ([]byte, error) {
		if executable != codebaseGraphGitExecutable || gitDir != codebaseGraphGitDir {
			return nil, errors.New("codebaseGraph Git scope does not match its installed base")
		}
		if err := validateCodebaseGraphRepository(); err != nil {
			return nil, err
		}
		output, err := workerlaunch.RunReadOnlyGit(ctx, executable, gitDir, input, arguments...)
		if err != nil {
			return nil, err
		}
		if err := validateCodebaseGraphRepository(); err != nil {
			return nil, err
		}
		return output, nil
	}
	reader, err := newImmutableGitReader(codebaseGraphGitExecutable, []GitSnapshotRegistration{{
		ProjectID: codebaseGraphProject, SelectionKey: codebaseGraphBaseCommit,
		GitDir: codebaseGraphGitDir, CommitID: codebaseGraphBaseCommit,
	}}, command)
	if err != nil {
		return nil, err
	}
	scope := contracts.EvidenceScope{ProjectId: codebaseGraphProject, SnapshotId: codebaseGraphBaseCommit}
	snapshot, ok := reader.scopes[scope]
	if !ok {
		return nil, errors.New("installed codebaseGraph base was not registered")
	}
	bare, err := reader.gitOutput(context.Background(), snapshot, "rev-parse", "--is-bare-repository")
	if err != nil || strings.TrimSpace(string(bare)) != "true" {
		return nil, errors.New("installed codebaseGraph Git repository is not bare")
	}
	return reader, nil
}

func validateCodebaseGraphInstallation() error {
	if err := requireCodebaseGraphNode(codebaseGraphNeedsDir, true, 0, 461, 0o710, 0o067); err != nil {
		return errors.New("installed codebaseGraph parent directory is invalid")
	}
	if err := requireCodebaseGraphRootAccess(filepath.Dir(codebaseGraphGitExecutable), true); err != nil {
		return errors.New("installed codebaseGraph Git directory is invalid")
	}
	if err := requireCodebaseGraphRootAccess(codebaseGraphGitExecutable, false); err != nil {
		return errors.New("installed codebaseGraph Git executable is invalid")
	}
	if err := requireCodebaseGraphNode(codebaseGraphScratch, true, 461, 461, 0o700, 0o077); err != nil {
		return errors.New("installed codebaseGraph scratch is invalid")
	}
	contents, err := os.ReadFile(codebaseGraphGitExecutable)
	if err != nil {
		return errors.New("installed codebaseGraph Git executable cannot be read")
	}
	pin := sha256.Sum256(contents)
	if hex.EncodeToString(pin[:]) != codebaseGraphGitSHA256 {
		return errors.New("installed codebaseGraph Git executable does not match its pin")
	}
	if err := validateCodebaseGraphRepository(); err != nil {
		return err
	}
	if err := validateCodebaseGraphGitClosure(codebaseGraphGitDir, 0, 461); err != nil {
		return fmt.Errorf("installed codebaseGraph Git closure is invalid: %w", err)
	}
	return nil
}

func validateCodebaseGraphRepository() error {
	if codebaseGraphGitDir != filepath.Clean(codebaseGraphGitDir) {
		return errors.New("installed codebaseGraph Git path is not canonical")
	}
	canonical, err := validateRegisteredGitDir(codebaseGraphGitDir)
	if err != nil || canonical != codebaseGraphGitDir {
		return errors.New("installed codebaseGraph Git repository is invalid")
	}
	for _, path := range []string{
		codebaseGraphGitDir,
		filepath.Join(codebaseGraphGitDir, "objects"),
		filepath.Join(codebaseGraphGitDir, "HEAD"),
		filepath.Join(codebaseGraphGitDir, "config"),
	} {
		info, err := os.Lstat(path)
		if err != nil {
			return errors.New("installed codebaseGraph Git metadata is unavailable")
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !noCodebaseGraphACL(path) || !ok || stat.Uid != 0 || stat.Gid != 461 || info.Mode()&0o027 != 0 {
			return errors.New("installed codebaseGraph Git metadata is not root-owned and read-only")
		}
		if info.IsDir() && info.Mode().Perm()&0o050 != 0o050 {
			return errors.New("installed codebaseGraph Git directory is not readable by its broker")
		}
		if info.Mode().IsRegular() && (stat.Nlink != 1 || info.Mode().Perm()&0o040 == 0) {
			return errors.New("installed codebaseGraph Git file is not privately readable")
		}
	}
	infoDir := filepath.Join(codebaseGraphGitDir, "objects", "info")
	if _, err := os.Lstat(infoDir); err == nil {
		if err := requireCodebaseGraphNode(infoDir, true, 0, 461, 0o050, 0o027); err != nil {
			return errors.New("installed codebaseGraph object metadata is invalid")
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return errors.New("installed codebaseGraph object metadata cannot be inspected")
	}
	if err := validateCodebaseGraphConfig(); err != nil {
		return err
	}
	for _, alternate := range []string{
		filepath.Join(codebaseGraphGitDir, "objects", "info", "alternates"),
		filepath.Join(codebaseGraphGitDir, "objects", "info", "http-alternates"),
	} {
		if _, err := os.Lstat(alternate); err == nil || !errors.Is(err, fs.ErrNotExist) {
			return errors.New("installed codebaseGraph Git alternates are unsupported")
		}
	}
	return nil
}

// validateCodebaseGraphGitClosure walks the installed snapshot once before registration.
func validateCodebaseGraphGitClosure(root string, uid, gid uint32) error {
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil || canonical != root {
		return errors.New("Git snapshot root must be canonical and contain no symlink")
	}
	return filepath.WalkDir(root, func(path string, _ os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(root, path)
		if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return errors.New("Git snapshot entry escaped its root")
		}
		info, err := os.Lstat(path)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return errors.New("Git snapshot contains an unavailable or linked entry")
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok || !noCodebaseGraphACL(path) || stat.Uid != uid || stat.Gid != gid || info.Mode().Perm()&0o027 != 0 {
			return errors.New("Git snapshot entry has an unsafe owner, ACL, or mode")
		}
		if info.IsDir() {
			if info.Mode().Perm()&0o050 != 0o050 {
				return errors.New("Git snapshot directory is not readable by its broker")
			}
			return nil
		}
		if !info.Mode().IsRegular() || stat.Nlink != 1 || info.Mode().Perm()&0o040 == 0 {
			return errors.New("Git snapshot file is not a private regular file")
		}
		return nil
	})
}

func validateCodebaseGraphConfig() error {
	file, err := os.Open(filepath.Join(codebaseGraphGitDir, "config"))
	if err != nil {
		return errors.New("installed codebaseGraph Git config is unavailable")
	}
	defer file.Close()
	section := ""
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			if strings.HasPrefix(section, "include") {
				return errors.New("installed codebaseGraph Git config includes external files")
			}
			continue
		}
		key, _, _ := strings.Cut(line, "=")
		key = strings.ToLower(strings.TrimSpace(key))
		if section == "core" && key == "worktree" {
			return errors.New("installed codebaseGraph bare repository has a worktree config")
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read installed codebaseGraph Git config: %w", err)
	}
	return nil
}

func requireCodebaseGraphRootAccess(path string, directory bool) error {
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil || canonical != path {
		return errors.New("path must be canonical and contain no symlink")
	}
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || directory != info.IsDir() || (!directory && !info.Mode().IsRegular()) {
		return errors.New("protected filesystem entry has the wrong type")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !noCodebaseGraphACL(path) || !ok || stat.Uid != 0 || info.Mode().Perm()&0o022 != 0 {
		return errors.New("protected filesystem entry is not root-owned and read-only")
	}
	mode := info.Mode().Perm()
	if directory {
		if !((stat.Gid == 461 && mode&0o010 != 0) || mode&0o001 != 0) {
			return errors.New("protected directory is not traversable by the broker")
		}
	} else {
		if !((stat.Gid == 461 && mode&0o050 == 0o050) || mode&0o005 == 0o005) || stat.Nlink != 1 {
			return errors.New("protected executable is not readable and executable by the broker")
		}
	}
	return nil
}

func noCodebaseGraphACL(path string) bool {
	pathCString := C.CString(path)
	defer C.free(unsafe.Pointer(pathCString))
	return C.codebasegraph_no_acl(pathCString) != 0
}

func requireCodebaseGraphNode(path string, directory bool, uid, gid uint32, required, forbidden os.FileMode) error {
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil || canonical != path {
		return errors.New("path must be canonical and contain no symlink")
	}
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || directory != info.IsDir() || (!directory && !info.Mode().IsRegular()) {
		return errors.New("protected filesystem entry has the wrong type")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !noCodebaseGraphACL(path) || !ok || stat.Uid != uid || stat.Gid != gid || info.Mode().Perm()&required != required || info.Mode().Perm()&forbidden != 0 {
		return errors.New("protected filesystem entry has the wrong owner or permissions")
	}
	if !directory && stat.Nlink != 1 {
		return errors.New("protected file must have one link")
	}
	return nil
}
