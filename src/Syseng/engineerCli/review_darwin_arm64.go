package engineerCli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	designcontrolcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// RunUnixReview runs a review command through the configured protected broker.
func RunUnixReview(ctx context.Context, args []string, socket string, writer io.Writer) error {
	if ctx == nil || writer == nil {
		return fmt.Errorf("engineer review requires a context and output writer")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(args) < 2 || args[0] != "review" {
		return fmt.Errorf("unsupported engineer review command")
	}
	command, err := parseReviewCommand(args[1], args[2:])
	if err != nil {
		return err
	}
	receipt, err := broker.RequestUnixEngineerReview(ctx, socket, command)
	if err != nil {
		return err
	}
	return json.NewEncoder(writer).Encode(receipt)
}

func parseReviewCommand(operation string, args []string) (contracts.ReviewCommand, error) {
	flags := flag.NewFlagSet("review "+operation, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	switch operation {
	case "offer":
		var command contracts.ReadReviewOffer
		flags.StringVar(&command.StageName, "stage", "", "review stage")
		if err := readRequiredReviewFlags(flags, args, &command.StageName); err != nil {
			return nil, err
		}
		return command, nil
	case "decide":
		var command contracts.DecideReviewOffer
		flags.StringVar(&command.OfferId, "offer-id", "", "review offer ID")
		flags.StringVar(&command.DraftId, "draft-id", "", "review draft ID")
		choice := flags.String("choice", "", "approve or withhold")
		var feedbackKind, earlierOfferId string
		var feedbackKindSet, earlierOfferIdSet bool
		flags.Func("feedback-kind", "clearCorrection, unresolvedDecision, or affectsEarlierApproval", func(raw string) error {
			if feedbackKindSet {
				return fmt.Errorf("feedback flags cannot be repeated")
			}
			feedbackKindSet = true
			feedbackKind = raw
			return nil
		})
		flags.Func("earlier-offer-id", "earlier review offer ID", func(raw string) error {
			if earlierOfferIdSet {
				return fmt.Errorf("feedback flags cannot be repeated")
			}
			earlierOfferIdSet = true
			earlierOfferId = raw
			return nil
		})
		var architectureReviewed, expectedBehaviourConfirmed, simplicityConfirmed bool
		var architectureReviewedSet, expectedBehaviourConfirmedSet, simplicityConfirmedSet bool
		bindReviewConfirmationFlag(flags, "architecture-reviewed", &architectureReviewed, &architectureReviewedSet)
		bindReviewConfirmationFlag(flags, "expected-behaviour-confirmed", &expectedBehaviourConfirmed, &expectedBehaviourConfirmedSet)
		bindReviewConfirmationFlag(flags, "simplicity-confirmed", &simplicityConfirmed, &simplicityConfirmedSet)
		if err := readRequiredReviewFlags(flags, args, &command.OfferId, &command.DraftId, choice); err != nil {
			return nil, err
		}
		command.Choice = designcontrolcontracts.UC01Decision(*choice)
		if command.Choice != designcontrolcontracts.UC01DecisionApprove && command.Choice != designcontrolcontracts.UC01DecisionWithhold {
			return nil, fmt.Errorf("review choice must be approve or withhold")
		}
		confirmationFlags := 0
		for _, seen := range []bool{architectureReviewedSet, expectedBehaviourConfirmedSet, simplicityConfirmedSet} {
			if seen {
				confirmationFlags++
			}
		}
		if confirmationFlags != 0 && confirmationFlags != 3 {
			return nil, fmt.Errorf("review decide requires all three final confirmations")
		}
		if command.Choice == designcontrolcontracts.UC01DecisionWithhold && confirmationFlags != 0 {
			return nil, fmt.Errorf("withhold cannot include final confirmations")
		}
		if confirmationFlags == 3 {
			command.FinalConfirmation = &contracts.UC01FinalConfirmation{
				ArchitectureReviewed:       architectureReviewed,
				ExpectedBehaviourConfirmed: expectedBehaviourConfirmed,
				SimplicityConfirmed:        simplicityConfirmed,
			}
		}
		if feedbackKindSet || earlierOfferIdSet {
			if command.Choice != designcontrolcontracts.UC01DecisionWithhold {
				return nil, fmt.Errorf("review feedback requires an ordinary withhold")
			}
			if confirmationFlags != 0 {
				return nil, fmt.Errorf("review feedback cannot include final confirmations")
			}
			if !feedbackKindSet {
				return nil, fmt.Errorf("review feedback requires --feedback-kind")
			}
			command.FeedbackKind = designcontrolcontracts.UC01FeedbackKind(feedbackKind)
			switch command.FeedbackKind {
			case designcontrolcontracts.UC01FeedbackKindClearCorrection, designcontrolcontracts.UC01FeedbackKindUnresolvedDecision:
				if earlierOfferIdSet {
					return nil, fmt.Errorf("--earlier-offer-id requires affectsEarlierApproval")
				}
			case designcontrolcontracts.UC01FeedbackKindAffectsEarlierApproval:
				if !earlierOfferIdSet || strings.TrimSpace(earlierOfferId) == "" {
					return nil, fmt.Errorf("affectsEarlierApproval requires --earlier-offer-id")
				}
				earlier := earlierOfferId
				command.EarlierOfferId = &earlier
			default:
				return nil, fmt.Errorf("unsupported review feedback kind")
			}
		}
		return command, nil
	case "reopen":
		var command contracts.ReopenApprovedStage
		revision := &command.ApprovedRevision
		flags.StringVar(&revision.StageName, "stage", "", "approved stage")
		flags.StringVar(&revision.RevisionKey, "revision", "", "approved revision key")
		flags.StringVar(&revision.Fingerprint, "fingerprint", "", "approved revision fingerprint")
		if err := readRequiredReviewFlags(flags, args, &revision.StageName, &revision.RevisionKey, &revision.Fingerprint); err != nil {
			return nil, err
		}
		return command, nil
	default:
		return nil, fmt.Errorf("unsupported engineer review command")
	}
}

func bindReviewConfirmationFlag(flags *flag.FlagSet, name string, value *bool, seen *bool) {
	flags.Func(name, "confirm final review", func(raw string) error {
		if *seen {
			return fmt.Errorf("final confirmation flags cannot be repeated")
		}
		*seen = true
		switch raw {
		case "true":
			*value = true
		case "false":
			*value = false
		default:
			return fmt.Errorf("final confirmations require an explicit true or false value")
		}
		return nil
	})
}

func readRequiredReviewFlags(flags *flag.FlagSet, args []string, values ...*string) error {
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments for %s", flags.Name())
	}
	for _, value := range values {
		if strings.TrimSpace(*value) == "" {
			return fmt.Errorf("%s requires all of its arguments", flags.Name())
		}
	}
	return nil
}
