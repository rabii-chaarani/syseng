package repositoryAdapter

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func registeredModelWorktreeIdentity(snapshot gitSnapshot) (fs.FileInfo, bool, error) {
	projectRoot := filepath.Dir(snapshot.gitDir)
	gitEntry, err := os.Stat(filepath.Join(projectRoot, ".git"))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if !os.SameFile(gitEntry, snapshot.identity.root) {
		return nil, false, nil
	}
	project, err := os.Stat(projectRoot)
	if err != nil || !project.IsDir() {
		return nil, false, errors.New("registered Git project directory is unavailable")
	}
	return project, true, nil
}
