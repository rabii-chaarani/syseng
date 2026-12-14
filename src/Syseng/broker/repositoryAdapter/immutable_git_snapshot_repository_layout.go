package repositoryAdapter

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func validateGitDirectoryLayout(gitDir string) error {
	for _, name := range []string{"HEAD", "config"} {
		if err := requireRegularGitFile(filepath.Join(gitDir, name)); err != nil {
			return errors.New("registered Git directory metadata is invalid")
		}
	}
	objects := filepath.Join(gitDir, "objects")
	if err := requireGitDirectory(objects); err != nil {
		return errors.New("registered Git object directory is invalid")
	}
	if _, err := os.Lstat(filepath.Join(gitDir, "commondir")); err == nil {
		return errors.New("linked-worktree Git directories are unsupported")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return errors.New("registered Git directory cannot be inspected")
	}
	return validateGitObjectLayout(objects)
}
