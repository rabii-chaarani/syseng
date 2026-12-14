package repositoryAdapter

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

func (reader *ImmutableGitReader) bareRepositoryWithoutProject(ctx context.Context, snapshot gitSnapshot) (fs.FileInfo, bool, error) {
	bare, err := reader.gitOutput(ctx, snapshot, "rev-parse", "--is-bare-repository")
	if err != nil {
		return nil, false, fmt.Errorf("establish registered Git project root: %w", err)
	}
	if strings.TrimSpace(string(bare)) == "true" {
		return nil, false, nil
	}
	return nil, false, errors.New("registered non-bare project root cannot be established")
}
