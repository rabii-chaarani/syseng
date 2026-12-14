package repositoryAdapter

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
)

func (reader *ImmutableGitReader) hasConfiguredCoreWorktree(ctx context.Context, snapshot gitSnapshot) (bool, error) {
	_, err := reader.gitOutput(ctx, snapshot, "config", "--get", "core.worktree")
	if err == nil {
		return true, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false, nil
	}
	return false, fmt.Errorf("inspect registered Git worktree configuration: %w", err)
}
