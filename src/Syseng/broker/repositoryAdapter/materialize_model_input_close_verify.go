package repositoryAdapter

import "errors"

func (input *MaterializedModelInput) verifyOwnedRoot() error {
	if !input.hasOwnedRootIdentity() {
		return errors.New("materialized model input root identity is unavailable")
	}
	if err := input.verifyParentIdentity(); err != nil {
		return err
	}
	if err := input.verifyRootEntryIdentity(); err != nil {
		return err
	}
	return input.verifyRootHandleIdentity()
}
