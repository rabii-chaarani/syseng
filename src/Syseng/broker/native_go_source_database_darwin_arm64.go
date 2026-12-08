//go:build darwin && arm64

package broker

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

func nativeSourceRecordsPath(path string) (string, error) {
	parent, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	info, err := os.Stat(parent)
	if err != nil {
		return "", err
	}
	owner, owned := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() || !owned || owner.Uid != uint32(os.Geteuid()) || info.Mode().Perm()&0o077 != 0 {
		return "", errors.New("native source records require a private, owned database directory")
	}
	path = filepath.Join(parent, filepath.Base(path))
	file, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return path, nil
	}
	if err != nil {
		return "", err
	}
	if !file.Mode().IsRegular() {
		return "", errors.New("native source records require a regular database file")
	}
	return path, nil
}
