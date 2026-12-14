package repositoryAdapter

import "fmt"

func (input *MaterializedModelInput) Close() error {
	if input == nil {
		return nil
	}
	input.closeMu.Lock()
	defer input.closeMu.Unlock()
	if input.closed {
		return input.closeErr
	}
	if err := input.verifyOwnedRoot(); err != nil {
		return input.abandon(err)
	}
	if err := input.root.Chmod(".", 0o700); err != nil {
		return input.abandon(fmt.Errorf("make owned model root removable: %w", err))
	}
	if err := clearModelInputRoot(input.root, "."); err != nil {
		return input.abandon(fmt.Errorf("clear owned model root: %w", err))
	}
	if err := input.root.Close(); err != nil {
		input.root = nil
		return input.abandon(fmt.Errorf("close owned model root: %w", err))
	}
	input.root = nil
	return input.removeOwnedRoot()
}
