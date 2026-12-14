package repositoryAdapter

import (
	"context"
	"fmt"
)

func (reader *ImmutableGitReader) writeMaterializedModelFiles(ctx context.Context, snapshot gitSnapshot, input *MaterializedModelInput, sources []modelInputSource) error {
	for _, source := range sources {
		if err := ctx.Err(); err != nil {
			return err
		}
		contents, err := reader.readRegularGitBlob(ctx, snapshot, source.entry, source.path)
		if err != nil {
			return fmt.Errorf("read committed model source %q: %w", source.path, err)
		}
		if err := writeModelInputFile(input.root, source.path, contents); err != nil {
			return fmt.Errorf("materialize committed model source %q: %w", source.path, err)
		}
		input.Files = append(input.Files, ModelInputFile{Path: source.path, Mode: source.entry.mode, BlobID: source.entry.objectID})
	}
	return nil
}
