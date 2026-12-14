package repositoryAdapter

import (
	"fmt"
	"io/fs"
	"os"
)

func verifyMaterializedDirectory(root *os.Root, directory string, expected map[string]modelInputChild) error {
	entries, err := fs.ReadDir(root.FS(), directory)
	if err != nil {
		return fmt.Errorf("read materialized directory %q: %w", directory, err)
	}
	if len(entries) != len(expected) {
		return fmt.Errorf("materialized directory %q has %d actual names, expected %d exact Git names", directory, len(entries), len(expected))
	}
	seen := make([]fs.FileInfo, 0, len(entries))
	for _, entry := range entries {
		info, err := verifyMaterializedEntry(root, directory, entry, expected)
		if err != nil {
			return err
		}
		for _, previous := range seen {
			if os.SameFile(previous, info) {
				return fmt.Errorf("materialized sibling names share a filesystem identity in %q", directory)
			}
		}
		seen = append(seen, info)
	}
	return nil
}
