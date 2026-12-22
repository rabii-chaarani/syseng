package modeladapter

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// A failed lookup is a selected read failure only for the final component
// of a canonical path under a verified directory in the admitted snapshot.
func (a Adapter) missingReviewEntry(ctx context.Context, root string, c *bc.ModelSelectionResolutionCall, err error) bool {
	if c.Operation != bc.ModelEvidenceOperationInspectDesignReview || c.Caller.Role != api.CallerRoleEngineer || os.Getenv("SYSENG_ENABLE_REVIEW_EVIDENCE") != "1" || ctx.Err() != nil || !errors.Is(err, fs.ErrNotExist) {
		return false
	}
	path, err := cleanModelPath(c.ModelEntry)
	if err != nil || filepath.ToSlash(path) != c.ModelEntry {
		return false
	}
	dir := root
	parts := strings.Split(path, string(filepath.Separator))
	if len(parts) < 2 {
		return false
	}
	for _, part := range parts[:len(parts)-1] {
		name, err := storedModelPathName(dir, part)
		if err != nil || name != part {
			return false
		}
		dir = filepath.Join(dir, name)
	}
	_, err = os.Lstat(filepath.Join(root, path))
	return errors.Is(err, fs.ErrNotExist)
}
