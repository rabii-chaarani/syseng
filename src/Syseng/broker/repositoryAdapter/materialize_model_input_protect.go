package repositoryAdapter

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func protectMaterializedModelInput(root *os.Root, sources []modelInputSource) error {
	for _, source := range sources {
		if err := root.Chmod(filepath.FromSlash(source.path), 0o400); err != nil {
			return fmt.Errorf("protect model input source %q: %w", source.path, err)
		}
	}
	for _, directory := range materializedModelDirectories(sources) {
		if err := root.Chmod(directory, 0o500); err != nil {
			return fmt.Errorf("protect model input directory %q: %w", directory, err)
		}
	}
	return root.Chmod(".", 0o500)
}

func verifyModelInputScratchIdentity(scratch modelInputScratch) error {
	current, err := os.Stat(scratch.path)
	if err != nil || !os.SameFile(scratch.identity, current) {
		return errors.New("model input scratch parent identity changed")
	}
	return nil
}
