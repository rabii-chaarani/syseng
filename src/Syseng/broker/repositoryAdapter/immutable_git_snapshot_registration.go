package repositoryAdapter

import (
	"errors"
	"strings"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (reader *ImmutableGitReader) addRegistration(registration GitSnapshotRegistration) error {
	if strings.TrimSpace(registration.ProjectID) == "" || strings.TrimSpace(registration.SelectionKey) == "" {
		return errors.New("Git snapshot registration requires a project and selection key")
	}
	key := gitSelectionKey{projectID: registration.ProjectID, key: registration.SelectionKey}
	if _, exists := reader.selections[key]; exists {
		return errors.New("duplicate Git snapshot project and selection registration")
	}
	snapshot, err := reader.registeredSnapshot(registration)
	if err != nil {
		return err
	}
	scope := contracts.EvidenceScope{ProjectId: registration.ProjectID, SnapshotId: snapshot.commitID}
	if existing, exists := reader.scopes[scope]; exists && existing.gitDir != snapshot.gitDir {
		return errors.New("registered Git snapshot scope maps to multiple repositories")
	}
	reader.selections[key] = snapshot
	reader.scopes[scope] = snapshot
	return nil
}
