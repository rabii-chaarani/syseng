package repositoryAdapter

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func newMaterializedModelInput(parent modelInputScratch, scope contracts.EvidenceScope, entryPath string) (*MaterializedModelInput, error) {
	for range 8 {
		name, err := newModelInputRootName()
		if err != nil {
			return nil, err
		}
		if err := parent.root.Mkdir(name, 0o700); err != nil {
			if errors.Is(err, fs.ErrExist) {
				continue
			}
			return nil, fmt.Errorf("create protected model input root: %w", err)
		}
		return openMaterializedModelInputRoot(parent, name, scope, entryPath)
	}
	return nil, errors.New("could not allocate a unique model input root")
}

func newModelInputRootName() (string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", fmt.Errorf("create model input root name: %w", err)
	}
	return "syseng-model-input-" + hex.EncodeToString(random[:]), nil
}
