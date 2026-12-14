package repositoryAdapter

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

type gitDirectoryIdentity struct {
	root    fs.FileInfo
	objects fs.FileInfo
}

func captureGitDirectoryIdentity(gitDir string) (gitDirectoryIdentity, error) {
	root, err := os.Lstat(gitDir)
	if err != nil || !root.IsDir() {
		return gitDirectoryIdentity{}, errors.New("registered Git directory is unavailable")
	}
	objects, err := os.Lstat(filepath.Join(gitDir, "objects"))
	if err != nil || !objects.IsDir() {
		return gitDirectoryIdentity{}, errors.New("registered Git object directory is unavailable")
	}
	return gitDirectoryIdentity{root: root, objects: objects}, nil
}

// Branch and worktree changes are permitted. The deployment-owned Git
// directory and its object-store layout must stay registered throughout a read.
func (snapshot gitSnapshot) verifyRepository() error {
	current, err := captureGitDirectoryIdentity(snapshot.gitDir)
	if err != nil {
		return err
	}
	if !os.SameFile(current.root, snapshot.identity.root) || !os.SameFile(current.objects, snapshot.identity.objects) {
		return errors.New("registered Git repository identity changed")
	}
	return validateGitDirectoryLayout(snapshot.gitDir)
}
