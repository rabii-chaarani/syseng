package repositoryAdapter

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

func (reader *ImmutableGitReader) registeredSnapshot(registration GitSnapshotRegistration) (gitSnapshot, error) {
	gitDir, err := validateRegisteredGitDir(registration.GitDir)
	if err != nil {
		return gitSnapshot{}, err
	}
	identity, err := captureGitDirectoryIdentity(gitDir)
	if err != nil {
		return gitSnapshot{}, err
	}
	snapshot := gitSnapshot{gitDir: gitDir, identity: identity, commitID: strings.ToLower(registration.CommitID)}
	format, err := reader.gitOutput(context.Background(), snapshot, "rev-parse", "--show-object-format=storage")
	if err != nil {
		return gitSnapshot{}, fmt.Errorf("read registered Git object format: %w", err)
	}
	snapshot.objectFormat = strings.TrimSpace(string(format))
	if !validGitObjectID(snapshot.commitID, snapshot.objectFormat) {
		return gitSnapshot{}, errors.New("registered Git snapshot ID is not a full object ID for its repository")
	}
	return reader.verifyRegisteredCommit(snapshot)
}

func (reader *ImmutableGitReader) verifyRegisteredCommit(snapshot gitSnapshot) (gitSnapshot, error) {
	objectType, err := reader.gitOutput(context.Background(), snapshot, "cat-file", "-t", snapshot.commitID)
	if err != nil || strings.TrimSpace(string(objectType)) != "commit" {
		return gitSnapshot{}, errors.New("registered Git snapshot ID is not a direct commit object")
	}
	commit, err := reader.gitOutput(context.Background(), snapshot, "cat-file", "-p", snapshot.commitID)
	if err != nil {
		return gitSnapshot{}, fmt.Errorf("read registered Git commit: %w", err)
	}
	snapshot.treeID, err = commitTreeID(commit, snapshot.objectFormat)
	return snapshot, err
}
