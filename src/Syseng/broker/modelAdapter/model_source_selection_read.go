package modeladapter

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func observeSourceSelectionRead(ctx context.Context, scope contracts.EvidenceScope, root, entry string) (*contracts.ModelSelectionReadFailure, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	path := filepath.Join(root, filepath.FromSlash(entry))
	before, err := sourceSelectionIdentity(root, path)
	if err != nil {
		return nil, err
	}
	readErr, err := readConfinedSelectionFile(root, entry, before)
	if err != nil {
		return nil, err
	}
	after, err := sourceSelectionIdentity(root, path)
	if err != nil || !sameSourceSelection(before, after) {
		return nil, errors.New("verified source generation entry became unavailable during the read")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if readErr == nil {
		return nil, nil
	}
	return confinedModelReadFailure(scope, readErr), nil
}
