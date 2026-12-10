package observationwire

import (
	"errors"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func validateDesignNeeds(needs *contracts.UC01NeedsInformation) error {
	if needs == nil {
		return nil
	}
	if needs.ProblemContext != nil && !utf8.ValidString(*needs.ProblemContext) {
		return errors.New("invalid design problem context")
	}
	for _, answers := range [][]string{
		needs.AffectedStakeholders, needs.DesiredOutcomes, needs.Rationale, needs.Examples,
		needs.SignsOfSuccess, needs.KnownConstraints, needs.OpenQuestions,
	} {
		for _, answer := range answers {
			if !utf8.ValidString(answer) {
				return errors.New("invalid design interview answer")
			}
		}
	}
	return nil
}
