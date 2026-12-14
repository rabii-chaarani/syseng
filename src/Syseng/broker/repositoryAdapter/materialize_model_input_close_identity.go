package repositoryAdapter

import (
	"errors"
	"os"
)

func (input *MaterializedModelInput) verifyParentIdentity() error {
	parent, err := input.parentRoot.Stat(".")
	if err != nil || !os.SameFile(input.parentIdentity, parent) {
		return errors.New("model input scratch parent identity changed")
	}
	return nil
}

func (input *MaterializedModelInput) verifyRootEntryIdentity() error {
	entry, err := input.parentRoot.Lstat(input.rootName)
	if err != nil || !os.SameFile(input.rootIdentity, entry) {
		return errors.New("materialized model input root is missing or replaced")
	}
	return nil
}

func (input *MaterializedModelInput) verifyRootHandleIdentity() error {
	root, err := input.root.Stat(".")
	if err != nil || !os.SameFile(input.rootIdentity, root) {
		return errors.New("materialized model input root handle identity changed")
	}
	return nil
}
