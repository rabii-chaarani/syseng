package artifactgeneration

import (
	"context"
	"fmt"
	agcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
)

func (session *sourceEvidenceSession) prepare(ctx context.Context, language string) (agcontracts.SourceInvocationInput, error) {
	units, readable, err := session.readModel(ctx)
	if err != nil {
		return agcontracts.SourceInvocationInput{}, err
	}
	switch language {
	case "Rust":
		if readable && len(units) == 1 && isVerifiedRustMain(units[0]) {
			return sourceRustMainInput(units[0].QualifiedName), nil
		}
		fallthrough
	case "TypeScript", "JavaScript":
		return agcontracts.SourceInvocationInput{}, fmt.Errorf("UC05 Go emitter received target %q", language)
	}
	input := agcontracts.SourceInvocationInput{Request: agcontracts.SourceRequest{
		ModelReadable: readable, TargetLanguage: language, LanguageUsable: language == "Go",
	}}
	if input.Request.ModelReadable && input.Request.LanguageUsable {
		input.Request.Parts, input.Emission, err = emitGoSources(units, func(directory string) (sourceGoModuleIdentity, error) {
			return session.readModule(ctx, directory)
		})
	}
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
