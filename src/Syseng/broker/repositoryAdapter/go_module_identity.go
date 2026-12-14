package repositoryAdapter

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func observeCommittedGoModule(ctx context.Context, call contracts.RepositoryEvidenceCall, root string, manifest []byte, executable, scratchRoot string) (contracts.RepositoryEvidenceResult, error) {
	modulePath, err := readGoModuleIdentity(ctx, executable, scratchRoot, manifest)
	if errors.Is(err, errInvalidGoManifest) {
		return unavailableGoModule(call, "the nearest committed go.mod is invalid"), nil
	}
	if err != nil {
		return contracts.RepositoryEvidenceResult{}, err
	}
	return goModuleReceipt(call, contracts.GoModuleObservation{
		PackageDirectory: *call.GoPackageDirectory, Status: contracts.GoModuleStatusResolved, Root: &root, ModulePath: &modulePath,
	}), nil
}
