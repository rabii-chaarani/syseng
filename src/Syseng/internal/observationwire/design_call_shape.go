package observationwire

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func validateOpeningDesignCall(request contracts.DesignCall) error {
	if request.ProblemInput == nil || request.ProblemInput.Text == nil ||
		strings.TrimSpace(*request.ProblemInput.Text) == "" || !utf8.ValidString(*request.ProblemInput.Text) ||
		request.Draft != nil || request.Simulation != nil {
		return errors.New("this native design route requires a valid interview problem statement")
	}
	for _, ref := range request.ProblemInput.SupportingMaterialReferences {
		if !utf8.ValidString(ref) {
			return errors.New("invalid design material reference")
		}
	}
	return validateDesignNeeds(request.NeedsInput)
}
