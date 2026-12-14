package repositoryAdapter

import (
	"errors"
	"fmt"
	"os"
)

func (input *MaterializedModelInput) abandon(err error) error {
	if input.root != nil {
		if closeErr := input.root.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
		input.root = nil
	}
	if input.parentRoot != nil {
		if closeErr := input.parentRoot.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
		input.parentRoot = nil
	}
	input.closed = true
	input.closeErr = err
	return err
}

func (input *MaterializedModelInput) removeOwnedRoot() error {
	entry, err := input.parentRoot.Lstat(input.rootName)
	if err != nil || !os.SameFile(input.rootIdentity, entry) {
		return input.abandon(errors.New("materialized model input root changed before retirement"))
	}
	if err := input.parentRoot.Remove(input.rootName); err != nil {
		return input.abandon(fmt.Errorf("remove owned model input root: %w", err))
	}
	if err := input.parentRoot.Close(); err != nil {
		input.parentRoot = nil
		return input.abandon(fmt.Errorf("close model input scratch parent: %w", err))
	}
	input.parentRoot = nil
	input.closed = true
	return nil
}
