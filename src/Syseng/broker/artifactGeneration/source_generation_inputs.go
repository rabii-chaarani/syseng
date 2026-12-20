package artifactgeneration

import (
	"context"

	agcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
)

func (session *sourceEvidenceSession) prepare(ctx context.Context, language string) (agcontracts.SourceInvocationInput, error) {
	units, readable, err := session.readModel(ctx)
	if err != nil {
		return agcontracts.SourceInvocationInput{}, err
	}
	emit := session.sourceBackend(ctx, language)
	input := agcontracts.SourceInvocationInput{Request: agcontracts.SourceRequest{
		ModelReadable: readable, TargetLanguage: language, LanguageUsable: emit != nil,
	}}
	if !readable || emit == nil {
		return input, nil
	}
	if language == "Rust" && len(units) == 1 && isVerifiedRustMain(units[0]) {
		return sourceRustMainInput(units[0].QualifiedName), nil
	}
	input.Request.Parts, input.Emission, err = emit(units)
	return input, err
}

func sourceRustMainInput(partName string) agcontracts.SourceInvocationInput {
	return agcontracts.SourceInvocationInput{
		Request: agcontracts.SourceRequest{
			ModelReadable: true, TargetLanguage: "Rust", LanguageUsable: true,
			Parts: []agcontracts.PartEvidence{{
				PartName: partName, BehaviourAndDependenciesSpecified: true,
				FullFileKeys: []string{sourceRustMainPath},
			}},
		},
		Emission: &agcontracts.SourceEmission{Files: sourceRustMainFiles()},
	}
}
