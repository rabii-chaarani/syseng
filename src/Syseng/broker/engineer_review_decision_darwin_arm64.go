//go:build darwin && arm64

package broker

import (
	"encoding/json"
	"errors"
	"strings"

	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func decodeEngineerReviewDecision(request json.RawMessage) (contracts.ReviewCommand, error) {
	fields, err := decodeEngineerReviewFields(request, []string{"offerId", "draftId", "choice"}, "scenarioDecision")
	if err != nil {
		return nil, errors.New("invalid engineer.review decision request")
	}
	if optional, present := fields["scenarioDecision"]; present && !validScenarioDecisionShape(optional) {
		return nil, errors.New("invalid engineer.review scenario decision")
	}
	var command contracts.DecideReviewOffer
	if err := json.Unmarshal(request, &command); err != nil || !validEngineerReviewVote(command) {
		return nil, errors.New("invalid engineer.review decision request")
	}
	return command, nil
}

func validEngineerReviewVote(command contracts.DecideReviewOffer) bool {
	return strings.TrimSpace(command.OfferId) != "" && strings.TrimSpace(command.DraftId) != "" &&
		(command.Choice == dc.UC01DecisionApprove || command.Choice == dc.UC01DecisionWithhold)
}
