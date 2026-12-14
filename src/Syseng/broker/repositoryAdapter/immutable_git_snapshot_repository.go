package repositoryAdapter

import (
	"errors"
	"os"
	"path/filepath"
)

func validateRegisteredGitDir(gitDir string) (string, error) {
	if !filepath.IsAbs(gitDir) {
		return "", errors.New("registered Git directory must be absolute")
	}
	info, err := os.Lstat(gitDir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("registered Git directory is unavailable")
	}
	canonical, err := filepath.EvalSymlinks(gitDir)
	if err != nil {
		return "", errors.New("registered Git directory cannot be resolved")
	}
	canonical, err = filepath.Abs(canonical)
	if err != nil {
		return "", errors.New("registered Git directory cannot be resolved")
	}
	if err := validateGitDirectoryLayout(canonical); err != nil {
		return "", err
	}
	return canonical, nil
}
