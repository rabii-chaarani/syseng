package repositoryAdapter

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func openMaterializedModelInputRoot(parent modelInputScratch, name string, scope contracts.EvidenceScope, entryPath string) (*MaterializedModelInput, error) {
	identity, err := createdModelRootIdentity(parent.root, name)
	if err != nil {
		return nil, err
	}
	root, err := parent.root.OpenRoot(name)
	if err != nil {
		cleanupErr := removeVerifiedEmptyRoot(parent.root, name, identity)
		return nil, errors.Join(fmt.Errorf("open created model input root: %w", err), cleanupErr)
	}
	if err := verifyOpenedModelRoot(parent.root, root, name, identity); err != nil {
		_ = root.Close()
		cleanupErr := removeVerifiedEmptyRoot(parent.root, name, identity)
		return nil, errors.Join(err, cleanupErr)
	}
	path := filepath.Join(parent.path, name)
	return &MaterializedModelInput{
		Scope: scope, ModelEntry: entryPath, SnapshotRoot: path,
		rootName: name, rootPath: path, rootIdentity: identity, parentIdentity: parent.identity,
		parentRoot: parent.root, root: root,
	}, nil
}

func createdModelRootIdentity(parent *os.Root, name string) (fs.FileInfo, error) {
	identity, err := parent.Lstat(name)
	if err != nil {
		return nil, fmt.Errorf("establish created model input root identity: %w", err)
	}
	if !identity.IsDir() || identity.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("created model input root is not a real directory")
	}
	return identity, nil
}
