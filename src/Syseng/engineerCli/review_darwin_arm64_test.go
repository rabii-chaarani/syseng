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

func TestParseReviewCommandFeedbackKinds(t *testing.T) {
	for _, tc := range []struct {
		kind    designcontracts.UC01FeedbackKind
		earlier string
	}{
		{kind: designcontracts.UC01FeedbackKindClearCorrection},
		{kind: designcontracts.UC01FeedbackKindUnresolvedDecision},
		{kind: designcontracts.UC01FeedbackKindAffectsEarlierApproval, earlier: "offer-earlier"},
	} {
		t.Run(string(tc.kind), func(t *testing.T) {
			args := []string{"--offer-id", "offer-1", "--draft-id", "draft-1", "--choice", "withhold", "--feedback-kind", string(tc.kind)}
			if tc.earlier != "" {
				args = append(args, "--earlier-offer-id", tc.earlier)
			}
			got, err := parseReviewCommand("decide", args)
			if err != nil {
				t.Fatalf("parse feedback: %v", err)
			}
			command, ok := got.(contracts.DecideReviewOffer)
			if !ok || command.Choice != designcontracts.UC01DecisionWithhold || command.FeedbackKind != tc.kind {
				t.Fatalf("parsed feedback command = %#v", got)
			}
			if tc.earlier == "" {
				if command.EarlierOfferId != nil {
					t.Fatalf("earlier offer ID = %q, want absent", *command.EarlierOfferId)
				}
			} else if command.EarlierOfferId == nil || *command.EarlierOfferId != tc.earlier {
				t.Fatalf("earlier offer ID = %v, want %q", command.EarlierOfferId, tc.earlier)
			}
			encoded, err := json.Marshal(command)
			if err != nil {
				t.Fatalf("marshal feedback command: %v", err)
			}
			var wire map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &wire); err != nil {
				t.Fatalf("decode command JSON: %v", err)
			}
			if string(wire["feedbackKind"]) != `"`+string(tc.kind)+`"` {
				t.Fatalf("feedback kind wire value = %s", wire["feedbackKind"])
			}
			if tc.earlier == "" && wire["earlierOfferId"] != nil {
				t.Fatalf("unexpected earlier offer wire value %s", wire["earlierOfferId"])
			}
			if tc.earlier != "" && string(wire["earlierOfferId"]) != `"`+tc.earlier+`"` {
				t.Fatalf("earlier offer wire value = %s", wire["earlierOfferId"])
			}
		})
	}
	plain, err := parseReviewCommand("decide", []string{"--offer-id", "offer-1", "--draft-id", "draft-1", "--choice", "withhold"})
	if err != nil {
		t.Fatalf("parse ordinary withhold: %v", err)
	}
	if command := plain.(contracts.DecideReviewOffer); command.FeedbackKind != "" || command.EarlierOfferId != nil {
		t.Fatalf("ordinary withhold gained feedback: %#v", command)
	}
}

func TestParseReviewCommandRejectsInvalidFeedback(t *testing.T) {
	base := []string{"--offer-id", "offer-1", "--draft-id", "draft-1", "--choice", "withhold"}
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"unknown kind", []string{"--feedback-kind", "other"}},
		{"empty kind", []string{"--feedback-kind", ""}},
		{"null kind", []string{"--feedback-kind", "null"}},
		{"earlier offer without kind", []string{"--earlier-offer-id", "offer-earlier"}},
		{"missing earlier offer", []string{"--feedback-kind", "affectsEarlierApproval"}},
		{"empty earlier offer", []string{"--feedback-kind", "affectsEarlierApproval", "--earlier-offer-id", ""}},
		{"earlier offer with correction", []string{"--feedback-kind", "clearCorrection", "--earlier-offer-id", "offer-earlier"}},
		{"repeated kind", []string{"--feedback-kind", "clearCorrection", "--feedback-kind", "unresolvedDecision"}},
		{"repeated earlier offer", []string{"--feedback-kind", "affectsEarlierApproval", "--earlier-offer-id", "offer-a", "--earlier-offer-id", "offer-b"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append(append([]string(nil), base...), tc.args...)
			if _, err := parseReviewCommand("decide", args); err == nil {
				t.Fatal("invalid feedback command was accepted")
			}
		})
	}
	for _, tc := range []struct {
		name   string
		choice string
		flags  []string
	}{
		{"approval", "approve", []string{"--feedback-kind", "clearCorrection"}},
		{"final confirmation", "approve", []string{"--feedback-kind", "clearCorrection", "--architecture-reviewed=true", "--expected-behaviour-confirmed=true", "--simplicity-confirmed=true"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"--offer-id", "offer-1", "--draft-id", "draft-1", "--choice", tc.choice}
			args = append(args, tc.flags...)
			if _, err := parseReviewCommand("decide", args); err == nil {
				t.Fatal("feedback was accepted outside an ordinary withhold")
			}
		})
	}
}
