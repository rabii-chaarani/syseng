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
		if err := readRequiredReviewFlags(flags, args, &command.OfferId, &command.DraftId, choice); err != nil {
			return nil, err
		}
		command.Choice = designcontrolcontracts.UC01Decision(*choice)
		if command.Choice != designcontrolcontracts.UC01DecisionApprove && command.Choice != designcontrolcontracts.UC01DecisionWithhold {
			return nil, fmt.Errorf("review choice must be approve or withhold")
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
