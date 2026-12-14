package repositoryAdapter

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

func goModuleToolError(err error) error {
	var failed *exec.ExitError
	if errors.As(err, &failed) && failed.ExitCode() == 1 && isGoManifestError(string(failed.Stderr)) {
		return errInvalidGoManifest
	}
	return fmt.Errorf("pinned Go could not establish the main module: %w", err)
}

func isGoManifestError(stderr string) bool {
	stderr = strings.TrimSpace(stderr)
	for _, prefix := range []string{
		"go: error reading go.mod: missing module declaration.",
		"go: error reading go.mod: invalid module path: ",
		"go: malformed module path ",
	} {
		if strings.HasPrefix(stderr, prefix) {
			return true
		}
	}
	lines, ok := strings.CutPrefix(stderr, "go: errors parsing go.mod:\n")
	return ok && onlyGoDeclarationDiagnostics(lines)
}
