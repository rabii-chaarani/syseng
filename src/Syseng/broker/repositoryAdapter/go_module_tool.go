package repositoryAdapter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

var errInvalidGoManifest = errors.New("invalid Go module manifest")

func readGoModuleIdentity(ctx context.Context, executable, scratchRoot string, manifest []byte) (string, error) {
	scratch, err := os.MkdirTemp(scratchRoot, "syseng-go-module-")
	if err != nil {
		return "", fmt.Errorf("prepare isolated Go module observation: %w", err)
	}
	defer os.RemoveAll(scratch)
	copied := filepath.Join(scratch, "go.mod")
	if err := prepareGoModuleScratch(copied, manifest); err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, executable, "list", "-m", "-json", "-mod=readonly")
	cmd.Dir = scratch
	cmd.Env = []string{
		"PATH=" + filepath.Dir(executable), "GOENV=off", "GOTOOLCHAIN=local", "GOWORK=off",
		"GOPROXY=off", "GOSUMDB=off", "GOVCS=*:off", "GOTELEMETRY=off",
		"GOCACHE=" + filepath.Join(scratch, "cache"), "GOMODCACHE=" + filepath.Join(scratch, "modules"),
		"GOPATH=" + filepath.Join(scratch, "gopath"), "TMPDIR=" + filepath.Join(scratch, "tmp"), "TMP=" + filepath.Join(scratch, "tmp"), "TEMP=" + filepath.Join(scratch, "tmp"),
	}
	output, err := cmd.Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "", goModuleToolError(err)
	}
	return parseGoModuleIdentity(output, copied)
}

func prepareGoModuleScratch(copied string, manifest []byte) error {
	// Go ignores a module found directly in its system temporary directory.
	if err := os.Mkdir(filepath.Join(filepath.Dir(copied), "tmp"), 0o700); err != nil {
		return fmt.Errorf("prepare Go subprocess temporary directory: %w", err)
	}
	if err := os.WriteFile(copied, manifest, 0o600); err != nil {
		return fmt.Errorf("copy the exact committed manifest to scratch: %w", err)
	}
	return nil
}
