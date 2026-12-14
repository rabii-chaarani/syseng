package repositoryAdapter

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func validateGitObjectLayout(objects string) error {
	info := filepath.Join(objects, "info")
	if err := requireGitDirectoryIfPresent(info); err != nil {
		return errors.New("registered Git object metadata is invalid")
	}
	if _, err := os.Lstat(filepath.Join(info, "alternates")); err == nil {
		return errors.New("Git object alternates are unsupported")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return errors.New("registered Git object metadata cannot be inspected")
	}
	return nil
}
