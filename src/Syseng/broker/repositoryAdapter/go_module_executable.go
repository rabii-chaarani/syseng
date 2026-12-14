package repositoryAdapter

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func checkedGoExecutable(path, wantSHA256 string) (string, error) {
	if !filepath.IsAbs(path) || len(wantSHA256) != sha256.Size*2 {
		return "", errors.New("pinned Go executable and SHA-256 are required")
	}
	executable, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("resolve pinned Go executable: %w", err)
	}
	info, err := os.Lstat(executable)
	if err != nil {
		return "", fmt.Errorf("inspect pinned Go executable: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("pinned Go executable must be a regular file")
	}
	file, err := os.Open(executable)
	if err != nil {
		return "", fmt.Errorf("open pinned Go executable: %w", err)
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("verify pinned Go executable: %w", err)
	}
	if hex.EncodeToString(hash.Sum(nil)) != wantSHA256 {
		return "", errors.New("Go executable differs from the approved pin")
	}
	return executable, nil
}
