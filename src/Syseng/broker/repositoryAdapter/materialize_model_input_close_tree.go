package repositoryAdapter

import (
	"io/fs"
	"os"
	"path"
)

func clearModelInputRoot(root *os.Root, directory string) error {
	entries, err := fs.ReadDir(root.FS(), directory)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := clearModelInputEntry(root, directory, entry); err != nil {
			return err
		}
	}
	return nil
}

func clearModelInputEntry(root *os.Root, directory string, entry fs.DirEntry) error {
	child := path.Join(directory, entry.Name())
	info, err := root.Lstat(child)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink == 0 && info.IsDir() {
		if err := root.Chmod(child, 0o700); err != nil {
			return err
		}
		if err := clearModelInputRoot(root, child); err != nil {
			return err
		}
	}
	return root.Remove(child)
}
