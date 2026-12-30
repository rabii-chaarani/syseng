package repositoryAdapter

import (
	"context"
	"errors"
)

// ValidateGoSourceConfiguration checks the configured provider paths before source service startup.
func (reader *ImmutableGitReader) ValidateGoSourceConfiguration(ctx context.Context, modelScratch string, tool GoModuleTool) error {
	if reader == nil || ctx == nil {
		return errors.New("source configuration requires an active reader context")
	}
	if _, err := checkedGoExecutable(tool.Executable, tool.SHA256); err != nil {
		return err
	}
	for _, snapshot := range reader.scopes {
		if _, err := checkedModuleScratch(tool.ScratchRoot, snapshot.gitDir); err != nil {
			return err
		}
	}
	return reader.ValidateModelScratch(ctx, modelScratch)
}

func (reader *ImmutableGitReader) ValidateModelScratch(ctx context.Context, modelScratch string) error {
	for _, snapshot := range reader.scopes {
		scratch, err := modelInputScratchParent(ctx, reader, snapshot, modelScratch)
		if err != nil {
			return err
		}
		if err := scratch.root.Close(); err != nil {
			return err
		}
	}
	return nil
}
