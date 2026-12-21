package artifactgeneration

import (
	"context"
	"errors"
	"os"

	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func checkContractSelection(d bc.WorkflowDispatch, requested api.ModelSelection) error {
	if d.Attempt == nil || d.RepositoryEvidenceScope == nil {
		return errors.New("missing protected contract admission")
	}
	bound := d.ModelEvidenceSelection
	if bound == nil {
		failure := d.SourceGenerationSelectionReadFailure
		bound = &bc.BoundModelSelection{Scope: failure.Observation.Scope, ModelEntry: failure.ModelEntry}
	}
	if bound.Scope != *d.RepositoryEvidenceScope || (api.ModelSelection{SnapshotKey: bound.Scope.SnapshotId, ModelEntry: bound.ModelEntry}) != requested {
		return errors.New("contract selection does not match enrolled snapshot")
	}
	return nil
}

// RunContractOwner accepts only a dedicated generation connection backed by
// the broker's declaration-only provider. Ordinary source evidence is ineligible.
func RunContractOwner(ctx context.Context, port bc.WorkflowDispatchPort, allocate func() (bc.EvidenceExchange, error)) error {
	if os.Getenv("SYSENG_ENABLE_ARTIFACT_SETUP") != "1" {
		return errors.New("contract setup disabled")
	}
	return runSourceOwner(ctx, port, allocate, prepareContractInput)
}

func prepareContractInput(ctx context.Context, s *sourceEvidenceSession, d bc.WorkflowDispatch, q api.GenerateSource) (facts.SourceInvocationInput, error) {
	if err := checkContractSelection(d, q.Model); err != nil {
		return facts.SourceInvocationInput{}, err
	}
	return s.prepareContracts(ctx, q.TargetLanguage)
}
