package repositoryAdapter

import (
	"context"
	"fmt"
)

func verifyMaterializedModelInputReady(ctx context.Context, parent modelInputScratch, input *MaterializedModelInput) error {
	if err := input.verifyOwnedRoot(); err != nil {
		return fmt.Errorf("verify materialized root identity before provider use: %w", err)
	}
	if err := verifyModelInputScratchIdentity(parent); err != nil {
		return err
	}
	return ctx.Err()
}
