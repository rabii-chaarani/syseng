package repositoryAdapter

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

func (reader *ImmutableGitReader) gitOutput(ctx context.Context, snapshot gitSnapshot, arguments ...string) ([]byte, error) {
	return reader.gitQuery(ctx, snapshot, nil, arguments...)
}

func (reader *ImmutableGitReader) gitQuery(ctx context.Context, snapshot gitSnapshot, input io.Reader, arguments ...string) ([]byte, error) {
	if ctx == nil || ctx.Err() != nil {
		return nil, errors.New("Git snapshot operation was cancelled")
	}
	if err := snapshot.verifyRepository(); err != nil {
		return nil, err
	}
	var output []byte
	var err error
	if reader.gitCommand != nil {
		output, err = reader.gitCommand(ctx, reader.gitExecutable, snapshot.gitDir, input, arguments...)
	} else {
		args := []string{"--no-replace-objects", "--no-lazy-fetch", "--no-optional-locks", "--literal-pathspecs", "--git-dir", snapshot.gitDir}
		args = append(args, arguments...)
		command := exec.CommandContext(ctx, reader.gitExecutable, args...)
		command.Stdin = input
		command.Env = immutableGitEnvironment(reader.gitExecutable)
		output, err = command.Output()
	}
	if err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("Git operation cancelled: %w", ctx.Err())
		}
		return nil, fmt.Errorf("Git %s command failed: %w", arguments[0], err)
	}
	if err := snapshot.verifyRepository(); err != nil {
		return nil, err
	}
	return output, nil
}

func immutableGitEnvironment(gitExecutable string) []string {
	return []string{
		"PATH=" + filepath.Dir(gitExecutable),
		"LC_ALL=C", "TZ=UTC", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0", "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=",
	}
}
