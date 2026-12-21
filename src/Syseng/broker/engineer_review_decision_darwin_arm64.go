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
	fields, err := decodeEngineerReviewFields(request, []string{"offerId", "draftId", "choice"}, "scenarioDecision", "feedbackKind", "earlierOfferId", "finalConfirmation")
	if err != nil {
		return nil, errors.New("invalid engineer.review decision request")
	}
	_, hasScenarioDecision := fields["scenarioDecision"]
	_, hasFeedbackKind := fields["feedbackKind"]
	_, hasEarlierOfferId := fields["earlierOfferId"]
	_, hasFinalConfirmation := fields["finalConfirmation"]
	if hasScenarioDecision && hasFinalConfirmation {
		return nil, errors.New("invalid engineer.review decision request")
	}
	if optional, present := fields["scenarioDecision"]; present && !validScenarioDecisionShape(optional) {
		return nil, errors.New("invalid engineer.review scenario decision")
	}
	if optional, present := fields["finalConfirmation"]; present && !validEngineerReviewFinalConfirmationShape(optional) {
		return nil, errors.New("invalid engineer.review final confirmation")
	}
	var command contracts.DecideReviewOffer
	if err := json.Unmarshal(request, &command); err != nil || !validEngineerReviewVote(command) {
		return nil, errors.New("invalid engineer.review decision request")
	}
	if command.FinalConfirmation != nil && command.Choice == dc.UC01DecisionWithhold ||
		(hasFeedbackKind || hasEarlierOfferId) && !validEngineerReviewFeedback(command, hasEarlierOfferId) {
		return nil, errors.New("invalid engineer.review decision request")
	}
	return command, nil
}

func validEngineerReviewFeedback(command contracts.DecideReviewOffer, hasEarlierOfferId bool) bool {
	if command.Choice != dc.UC01DecisionWithhold || command.ScenarioDecision != nil || command.FinalConfirmation != nil {
		return false
	}
	switch command.FeedbackKind {
	case dc.UC01FeedbackKindClearCorrection, dc.UC01FeedbackKindUnresolvedDecision:
		return !hasEarlierOfferId
	case dc.UC01FeedbackKindAffectsEarlierApproval:
		return hasEarlierOfferId && command.EarlierOfferId != nil && strings.TrimSpace(*command.EarlierOfferId) != ""
	default:
		return false
	}
}

func validEngineerReviewVote(command contracts.DecideReviewOffer) bool {
	return strings.TrimSpace(command.OfferId) != "" && strings.TrimSpace(command.DraftId) != "" &&
		(command.Choice == dc.UC01DecisionApprove || command.Choice == dc.UC01DecisionWithhold)
}
