package repositoryAdapter

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"path/filepath"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// GitSnapshotRegistration binds an authenticated project's opaque selection
// key to one configured Git directory and a full, direct commit object ID.
type GitSnapshotRegistration struct {
	ProjectID    string
	SelectionKey string
	GitDir       string
	CommitID     string
}

// ImmutableGitReader reads literal regular blobs from deployment-registered
// Git commit snapshots. It has no repository-path or revision input surface.
type ImmutableGitReader struct {
	gitExecutable string
	gitCommand    gitCommandRunner
	selections    map[gitSelectionKey]gitSnapshot
	scopes        map[contracts.EvidenceScope]gitSnapshot
}

type gitCommandRunner func(context.Context, string, string, io.Reader, ...string) ([]byte, error)

type gitSelectionKey struct {
	projectID string
	key       string
}

type gitSnapshot struct {
	gitDir       string
	identity     gitDirectoryIdentity
	commitID     string
	objectFormat string
	treeID       string
}

type gitTreeEntry struct {
	mode     string
	typeName string
	objectID string
	name     []byte
}

// NewImmutableGitReader freezes verified repository registrations for this
// adapter instance. It does not read from the worktree or resolve moving refs.
func NewImmutableGitReader(gitExecutable string, registrations []GitSnapshotRegistration) (*ImmutableGitReader, error) {
	return newImmutableGitReader(gitExecutable, registrations, nil)
}

func newImmutableGitReader(gitExecutable string, registrations []GitSnapshotRegistration, gitCommand gitCommandRunner) (*ImmutableGitReader, error) {
	gitExecutable, err := validateGitExecutable(gitExecutable)
	if err != nil {
		return nil, err
	}
	if len(registrations) == 0 {
		return nil, errors.New("at least one immutable Git snapshot registration is required")
	}
	reader := &ImmutableGitReader{
		gitExecutable: gitExecutable,
		gitCommand:    gitCommand,
		selections:    make(map[gitSelectionKey]gitSnapshot, len(registrations)),
		scopes:        make(map[contracts.EvidenceScope]gitSnapshot, len(registrations)),
	}
	for _, registration := range registrations {
		if err := reader.addRegistration(registration); err != nil {
			return nil, err
		}
	}
	return reader, nil
}

func validateGitExecutable(gitExecutable string) (string, error) {
	if !filepath.IsAbs(gitExecutable) {
		return "", errors.New("Git executable must be an absolute path")
	}
	resolved, err := filepath.EvalSymlinks(gitExecutable)
	if err != nil {
		return "", errors.New("configured Git executable cannot be resolved")
	}
	resolved, err = filepath.Abs(resolved)
	if err != nil {
		return "", errors.New("configured Git executable cannot be resolved")
	}
	if _, err := exec.LookPath(resolved); err != nil {
		return "", errors.New("configured Git executable is unavailable")
	}
	return resolved, nil
}
