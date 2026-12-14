package repositoryAdapter

import (
	"errors"
	"io/fs"
	"os"
)

func requireRegularGitFile(name string) error {
	info, err := os.Lstat(name)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("not a regular file")
	}
	return nil
}

func requireGitDirectory(name string) error {
	info, err := os.Lstat(name)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("not a directory")
	}
	return nil
}

func requireGitDirectoryIfPresent(name string) error {
	if err := requireGitDirectory(name); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else {
		return err
	}
}
