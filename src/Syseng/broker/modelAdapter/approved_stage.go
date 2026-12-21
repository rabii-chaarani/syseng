package modeladapter

import (
	"context"
	"os"
	"path/filepath"
)

func stageApproved(ctx context.Context, root, entry, workspace string, overlay map[string]string) error {
	paths, err := modelSources(root, entry)
	if err != nil {
		return err
	}
	write := func(rel string, contents []byte) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		target := filepath.Join(workspace, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		return createStagedFile(target, contents, 0400)
	}
	for _, path := range paths {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if _, replaced := overlay[rel]; replaced {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := write(rel, data); err != nil {
			return err
		}
	}
	for rel, text := range overlay {
		if err := write(rel, []byte(text)); err != nil {
			return err
		}
	}
	return ctx.Err()
}
