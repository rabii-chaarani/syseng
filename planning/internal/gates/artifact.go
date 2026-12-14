package gates

import (
	"fmt"
	"os"
	"strings"
)

type artifact struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

func verifyArtifact(label string, value artifact) error {
	if value.Path == "" || strings.Contains(value.Path, "://") || strings.IndexByte(value.Path, 0) >= 0 {
		return fmt.Errorf("%s evidence requires a local file path", label)
	}
	if err := validSHA256(label, value.SHA256); err != nil {
		return err
	}
	file, err := os.Open(value.Path)
	if err != nil {
		return fmt.Errorf("%s artifact %q: %w", label, value.Path, err)
	}
	defer file.Close()
	actual, err := hashArtifact(label, value.Path, file)
	if err != nil {
		return err
	}
	if actual != value.SHA256 {
		return fmt.Errorf("%s artifact %q SHA-256 mismatch: recorded %s, found %s", label, value.Path, value.SHA256, actual)
	}
	return nil
}
