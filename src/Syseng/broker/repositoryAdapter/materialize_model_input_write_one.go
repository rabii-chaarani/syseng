package repositoryAdapter

import (
	"os"
	"path/filepath"
)

func writeModelInputFile(root *os.Root, relativePath string, contents []byte) error {
	name := filepath.FromSlash(relativePath)
	directory := filepath.Dir(name)
	if directory != "." {
		if err := root.MkdirAll(directory, 0o700); err != nil {
			return err
		}
	}
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := file.Write(contents); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return root.Chmod(name, 0o400)
}
