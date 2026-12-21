//go:build darwin && arm64

package engineerCli

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	designcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestParseReviewCommandFinalConfirmation(t *testing.T) {
	got, err := parseReviewCommand("decide", []string{
		"--offer-id", "offer-1", "--draft-id", "draft-1", "--choice", "approve",
		"--architecture-reviewed=false", "--expected-behaviour-confirmed=true", "--simplicity-confirmed=false",
	})
	if err != nil {
		t.Fatalf("parse final confirmation: %v", err)
	}
	command, ok := got.(contracts.DecideReviewOffer)
	if !ok || command.FinalConfirmation == nil {
		t.Fatalf("parsed command has no final confirmation: %#v", got)
	}
	want := contracts.UC01FinalConfirmation{ArchitectureReviewed: false, ExpectedBehaviourConfirmed: true, SimplicityConfirmed: false}
	if *command.FinalConfirmation != want {
		t.Fatalf("final confirmation = %#v, want %#v", *command.FinalConfirmation, want)
	}
	encoded, err := json.Marshal(command)
	if err != nil {
		t.Fatalf("marshal command: %v", err)
	}
	var wire map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &wire); err != nil {
		t.Fatalf("decode command JSON: %v", err)
	}
	var confirmation map[string]bool
	if err := json.Unmarshal(wire["finalConfirmation"], &confirmation); err != nil {
		t.Fatalf("decode final confirmation JSON: %v", err)
	}
	wantWire := map[string]bool{"architectureReviewed": false, "expectedBehaviourConfirmed": true, "simplicityConfirmed": false}
	if !reflect.DeepEqual(confirmation, wantWire) {
		t.Fatalf("wire confirmation = %#v, want %#v", confirmation, wantWire)
	}
}

func TestParseReviewCommandFinalConfirmationRequiresAllValues(t *testing.T) {
	_, err := parseReviewCommand("decide", []string{
		"--offer-id", "offer-1", "--draft-id", "draft-1", "--choice", "approve",
		"--architecture-reviewed=true", "--expected-behaviour-confirmed=true",
	})
	if err == nil || !strings.Contains(err.Error(), "all three final confirmations") {
		t.Fatalf("partial final confirmation error = %v", err)
	}
}

func TestParseReviewCommandWithholdDoesNotCarryFinalConfirmation(t *testing.T) {
	_, err := parseReviewCommand("decide", []string{
		"--offer-id", "offer-1", "--draft-id", "draft-1", "--choice", "withhold",
		"--architecture-reviewed=true", "--expected-behaviour-confirmed=true", "--simplicity-confirmed=true",
	})
	if err == nil || !strings.Contains(err.Error(), "withhold cannot include final confirmations") {
		t.Fatalf("withhold confirmation error = %v", err)
	}
}

func TestParseReviewCommandFinalConfirmationRequiresExplicitValues(t *testing.T) {
	_, err := parseReviewCommand("decide", []string{
		"--offer-id", "offer-1", "--draft-id", "draft-1", "--choice", "approve",
		"--architecture-reviewed", "--expected-behaviour-confirmed=true", "--simplicity-confirmed=false",
	})
	if err == nil || !strings.Contains(err.Error(), "explicit true or false value") {
		t.Fatalf("implicit boolean value error = %v", err)
	}
}

func TestParseReviewCommandRejectsRepeatedFinalConfirmationFlags(t *testing.T) {
	for name, architectureValues := range map[string][]string{
		"duplicate":   {"--architecture-reviewed=true", "--architecture-reviewed=true"},
		"conflicting": {"--architecture-reviewed=true", "--architecture-reviewed=false"},
	} {
		t.Run(name, func(t *testing.T) {
			args := []string{"--offer-id", "offer-1", "--draft-id", "draft-1", "--choice", "approve"}
			args = append(args, architectureValues...)
			args = append(args, "--expected-behaviour-confirmed=true", "--simplicity-confirmed=true")
			_, err := parseReviewCommand("decide", args)
			if err == nil || !strings.Contains(err.Error(), "final confirmation flags cannot be repeated") {
				t.Fatalf("repeated final confirmation error = %v", err)
			}
		})
	}
}

func TestParseReviewCommandRequiresLiteralBooleanConfirmationValues(t *testing.T) {
	for _, value := range []string{"1", "t"} {
		t.Run(value, func(t *testing.T) {
			_, err := parseReviewCommand("decide", []string{
				"--offer-id", "offer-1", "--draft-id", "draft-1", "--choice", "approve",
				"--architecture-reviewed=" + value, "--expected-behaviour-confirmed=true", "--simplicity-confirmed=true",
			})
			if err == nil || !strings.Contains(err.Error(), "explicit true or false") {
				t.Fatalf("nonliteral confirmation value %q error = %v", value, err)
			}
		})
	}
}

func TestParseReviewCommandRejectsRepeatedConfirmationsAfterDraftValue(t *testing.T) {
	_, err := parseReviewCommand("decide", []string{
		"--offer-id", "offer-1", "--draft-id", "--", "--choice", "approve",
		"--architecture-reviewed=true", "--architecture-reviewed=false",
		"--expected-behaviour-confirmed=true", "--simplicity-confirmed=true",
	})
	if err == nil || !strings.Contains(err.Error(), "final confirmation flags cannot be repeated") {
		t.Fatalf("repeated confirmation after draft value error = %v", err)
	}
}

func TestParseReviewCommandOrdinaryApprovalHasNoFinalConfirmation(t *testing.T) {
	got, err := parseReviewCommand("decide", []string{"--offer-id", "offer-1", "--draft-id", "draft-1", "--choice", "approve"})
	if err != nil {
		t.Fatalf("parse ordinary approval: %v", err)
	}
	command, ok := got.(contracts.DecideReviewOffer)
	if !ok || command.Choice != designcontracts.UC01DecisionApprove || command.FinalConfirmation != nil {
		t.Fatalf("ordinary approval command = %#v", got)
	}
}
