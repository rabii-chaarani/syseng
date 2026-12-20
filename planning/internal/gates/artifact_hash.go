package gates

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

func hashArtifact(label, path string, file *os.File) (string, error) {
	before, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("stat %s artifact %q: %w", label, path, err)
	}
	if !before.Mode().IsRegular() {
		return "", fmt.Errorf("%s artifact %q must be a regular local file", label, path)
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("read %s artifact %q: %w", label, path, err)
	}
	after, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("restat %s artifact %q: %w", label, path, err)
	}
	if before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return "", fmt.Errorf("%s artifact %q changed while it was being verified", label, path)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
