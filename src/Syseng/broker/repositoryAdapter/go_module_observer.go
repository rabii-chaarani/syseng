package repositoryAdapter

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// GoModuleTool is the executable and private scratch configured by the provider.
type GoModuleTool struct {
	Executable  string
	SHA256      string
	ScratchRoot string
}

// ObserveGoModule resolves module identity from the registered commit. The
// executable path and SHA-256 come from the trusted provider configuration.
func (reader *ImmutableGitReader) ObserveGoModule(ctx context.Context, call contracts.RepositoryEvidenceCall, tool GoModuleTool) (contracts.RepositoryEvidenceResult, error) {
	var empty contracts.RepositoryEvidenceResult
	if ctx == nil || ctx.Err() != nil {
		return empty, errors.New("active context is required for UC05 Go module evidence")
	}
	if err := validateGoModuleRequest(call); err != nil {
		return empty, err
	}
	executable, scratchRoot, err := reader.goModuleToolPaths(call.Scope, tool)
	if err != nil {
		return empty, err
	}
	root, manifest, err := reader.nearestGoManifest(ctx, call.Scope, *call.GoPackageDirectory)
	if ctx.Err() != nil {
		return empty, ctx.Err()
	}
	if errors.Is(err, errCommittedGitPathAbsent) {
		return unavailableGoModule(call, "no enclosing go.mod in the verified repository snapshot"), nil
	}
	if err != nil {
		return empty, err
	}
	return observeCommittedGoModule(ctx, call, root, manifest, executable, scratchRoot)
}

func unavailableGoModule(call contracts.RepositoryEvidenceCall, reason string) contracts.RepositoryEvidenceResult {
	return goModuleReceipt(call, contracts.GoModuleObservation{
		PackageDirectory: *call.GoPackageDirectory, Status: contracts.GoModuleStatusUnavailable, Gap: &reason,
	})
}
