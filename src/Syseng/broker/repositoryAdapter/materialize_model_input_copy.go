package repositoryAdapter

import (
	"context"
	"errors"
	"fmt"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (reader *ImmutableGitReader) copyMaterializedModelInput(ctx context.Context, scope contracts.EvidenceScope, snapshot gitSnapshot, entryPath string, parent modelInputScratch, sources []modelInputSource) (*MaterializedModelInput, error) {
	input, err := newMaterializedModelInput(parent, scope, entryPath)
	if err != nil {
		return nil, errors.Join(err, parent.root.Close())
	}
	return finishMaterializedModelInput(ctx, reader, snapshot, parent, input, sources)
}

func finishMaterializedModelInput(ctx context.Context, reader *ImmutableGitReader, snapshot gitSnapshot, parent modelInputScratch, input *MaterializedModelInput, sources []modelInputSource) (_ *MaterializedModelInput, resultErr error) {
	complete := false
	defer func() {
		if !complete {
			if cleanupErr := input.Close(); cleanupErr != nil {
				resultErr = errors.Join(resultErr, fmt.Errorf("remove incomplete model input: %w", cleanupErr))
			}
		}
	}()
	if err := reader.writeMaterializedModelFiles(ctx, snapshot, input, sources); err != nil {
		return nil, err
	}
	if err := verifyMaterializedPathIdentity(input.root, sources); err != nil {
		return nil, err
	}
	if err := protectMaterializedModelInput(input.root, sources); err != nil {
		return nil, err
	}
	if err := verifyMaterializedModelInputReady(ctx, parent, input); err != nil {
		return nil, err
	}
	complete = true
	return input, nil
}
