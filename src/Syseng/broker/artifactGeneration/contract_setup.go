package artifactgeneration

import (
	"context"
	"errors"

	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (s *sourceEvidenceSession) prepareContracts(ctx context.Context, language string) (facts.SourceInvocationInput, error) {
	units, readable, err := s.readModel(ctx)
	input := facts.SourceInvocationInput{Request: facts.SourceRequest{ModelReadable: readable, TargetLanguage: language, LanguageUsable: s.sourceBackend(ctx, language) != nil}}
	if err != nil || !readable || !input.Request.LanguageUsable {
		return input, err
	}
	for _, u := range units {
		if len(u.Declarations) != 0 {
			return input, errors.New("unexpected contract declaration")
		}
		input.Request.Parts = append(input.Request.Parts, facts.PartEvidence{PartName: u.QualifiedName, MissingDependencies: append([]string{}, u.Gaps...)})
	}
	return input, nil
}

func checkContractSelection(d bc.WorkflowDispatch, requested api.ModelSelection) error {
	if d.Attempt == nil || d.RepositoryEvidenceScope == nil {
		return errors.New("missing protected contract admission")
	}
	bound := d.ModelEvidenceSelection
	if bound == nil {
		failure := d.SourceGenerationSelectionReadFailure
		bound = &bc.BoundModelSelection{Scope: failure.Observation.Scope, ModelEntry: failure.ModelEntry}
	}
	if bound.Scope != *d.RepositoryEvidenceScope || bound.Scope.SnapshotId != requested.SnapshotKey || bound.ModelEntry != requested.ModelEntry {
		return errors.New("contract selection does not match enrolled snapshot")
	}
	return nil
}
