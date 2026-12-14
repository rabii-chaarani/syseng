package repositoryAdapter

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func checkedModuleScratch(configured, gitDirectory string) (string, error) {
	if !filepath.IsAbs(configured) {
		return "", errors.New("private Go module scratch root is required")
	}
	scratch, err := filepath.EvalSymlinks(configured)
	if err != nil {
		return "", fmt.Errorf("resolve private Go module scratch root: %w", err)
	}
	project := gitDirectory
	if strings.EqualFold(filepath.Base(project), ".git") {
		project = filepath.Dir(project)
	}
	inside, err := hasPhysicalAncestor(scratch, project)
	if err != nil {
		return "", err
	}
	if inside {
		return "", errors.New("Go module scratch root is inside the registered repository")
	}
	info, err := os.Stat(scratch)
	if err != nil {
		return "", fmt.Errorf("inspect private Go module scratch root: %w", err)
	}
	if !info.IsDir() {
		return "", errors.New("private Go module scratch root must be a directory")
	}
	return scratch, nil
}
