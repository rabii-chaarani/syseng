package artifactgeneration

import (
	"context"
	"errors"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/contractproof"

	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
)

func (s *sourceEvidenceSession) prepareContracts(ctx context.Context, language string) (facts.SourceInvocationInput, error) {
	s.verifyModel = func(result *bc.ModelEvidenceResult) error {
		if !contractproof.Consume(ctx, result) {
			return errors.New("missing declaration-only provider proof")
		}
		return nil
	}
	units, readable, err := s.readModel(ctx)
	input := facts.SourceInvocationInput{Request: facts.SourceRequest{ModelReadable: readable, TargetLanguage: language, LanguageUsable: s.sourceBackend(ctx, language) != nil}}
	if err != nil || !readable || !input.Request.LanguageUsable {
		return input, err
	}
	input.Request.Parts, input.Emission, err = emitContracts(units, language)
	return input, err
}
