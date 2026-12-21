package artifactgeneration

import (
	"context"
	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
)

func (s *sourceEvidenceSession) prepareContracts(ctx context.Context, language string) (facts.SourceInvocationInput, error) {
	s.contractsOnly = true
	units, readable, err := s.readModel(ctx)
	input := facts.SourceInvocationInput{Request: facts.SourceRequest{ModelReadable: readable, TargetLanguage: language, LanguageUsable: contractTargets[language].render != nil}}
	if err != nil || !readable || !input.Request.LanguageUsable {
		return input, err
	}
	input.Request.Parts, input.Emission, err = emitContracts(units, language)
	return input, err
}
