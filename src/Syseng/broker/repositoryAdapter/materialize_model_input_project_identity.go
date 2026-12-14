package repositoryAdapter

import (
	"context"
	"errors"
	"io/fs"
)

func (reader *ImmutableGitReader) modelInputProtectedIdentities(ctx context.Context, snapshot gitSnapshot) ([]fs.FileInfo, error) {
	identities := []fs.FileInfo{snapshot.identity.root, snapshot.identity.objects}
	project, exists, err := reader.modelInputProjectIdentity(ctx, snapshot)
	if err != nil {
		return nil, err
	}
	if exists {
		identities = append(identities, project)
	}
	return identities, nil
}

func (reader *ImmutableGitReader) modelInputProjectIdentity(ctx context.Context, snapshot gitSnapshot) (fs.FileInfo, bool, error) {
	configured, err := reader.hasConfiguredCoreWorktree(ctx, snapshot)
	if err != nil {
		return nil, false, err
	}
	if configured {
		return nil, false, errors.New("registered Git core.worktree prevents physical project-root verification")
	}
	project, exists, err := registeredModelWorktreeIdentity(snapshot)
	if err != nil || exists {
		return project, exists, err
	}
	return reader.bareRepositoryWithoutProject(ctx, snapshot)
}
