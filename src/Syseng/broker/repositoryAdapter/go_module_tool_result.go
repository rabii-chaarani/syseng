package repositoryAdapter

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

func parseGoModuleIdentity(output []byte, copied string) (string, error) {
	var observed struct {
		Path  string
		GoMod string
		Main  bool
	}
	if err := json.Unmarshal(output, &observed); err != nil {
		return "", fmt.Errorf("decode the observed Go module: %w", err)
	}
	if !observed.Main || !filepath.IsAbs(observed.GoMod) || strings.TrimSpace(observed.Path) == "" {
		return "", errors.New("Go did not identify a main module for the copied manifest")
	}
	if !sameModulePath(copied, observed.GoMod) ||
		!sameModulePath(filepath.Dir(copied), filepath.Dir(observed.GoMod)) {
		return "", errors.New("Go examined a different main module manifest")
	}
	return observed.Path, nil
}
