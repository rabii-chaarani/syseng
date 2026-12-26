//go:build syseng_codebasegraph && cgo

package engineerCli

import (
	"context"
	"errors"
	"strings"
	"testing"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestN1ReviewReceiptPresentationReflectsOwnerOutcome(t *testing.T) {
	finding := "Needs validation found an unresolved model check in N1."
	for _, test := range []struct {
		name    string
		receipt api.ReviewReceipt
		want    string
	}{
		{name: "approved", receipt: api.ReviewReceipt{Outcome: api.UC01OutcomeAccepted}, want: "Needs approval was recorded."},
		{name: "withheld", receipt: api.ReviewReceipt{Outcome: api.UC01OutcomeQuestion, Reason: "approval was withheld"}, want: "Approval was withheld."},
		{name: "validation failed", receipt: api.ReviewReceipt{Outcome: api.UC01OutcomeFailed, Reason: finding}, want: finding},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := n1ReviewReceiptPresentation(test.receipt)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(got, test.want) {
				t.Fatalf("presentation %q missing owner result %q", got, test.want)
			}
			if test.name == "validation failed" && (strings.Contains(got, "Approve Needs") || strings.Contains(got, "Withhold")) {
				t.Fatal("validation failure includes vote controls")
			}
		})
	}
}

func TestPresentN1ReviewOutcomeDoesNotRetryOrInventStatus(t *testing.T) {
	ctx := t.Context()
	ownerErr := errors.New("ack lost")
	shown := 0
	var text string
	receipt, err := presentN1ReviewOutcome(ctx, api.ReviewReceipt{}, ownerErr, func(_ context.Context, content string) error {
		shown++
		text = content
		return nil
	})
	if !errors.Is(err, ownerErr) || receipt.Outcome != "" || shown != 1 {
		t.Fatalf("receipt=%+v err=%v shown=%d", receipt, err, shown)
	}
	for _, want := range []string{"SysEng could not confirm the review outcome.", "Do not resubmit this decision."} {
		if !strings.Contains(text, want) {
			t.Errorf("error presentation missing %q", want)
		}
	}
	if strings.Contains(text, ":") {
		t.Fatalf("error presentation contains an unexpected colon: %q", text)
	}
	if strings.Contains(text, "approval accepted") || strings.Contains(text, "approval withheld") {
		t.Fatalf("error presentation claimed an owner outcome: %q", text)
	}
}

func TestPresentN1ReviewOutcomeShowsExactFailedFindingWithoutVotes(t *testing.T) {
	ctx := t.Context()
	finding := "N1 validation failed: authorized finding 17"
	receipt := api.ReviewReceipt{Outcome: api.UC01OutcomeFailed, Reason: finding}
	shown := 0
	got, err := presentN1ReviewOutcome(ctx, receipt, nil, func(_ context.Context, content string) error {
		shown++
		if !strings.Contains(content, finding) || strings.Contains(content, "Approve Needs") || strings.Contains(content, "Withhold") {
			t.Fatalf("unsafe failure presentation %q", content)
		}
		return nil
	})
	if err != nil || got.Outcome != receipt.Outcome || got.Reason != finding || shown != 1 {
		t.Fatalf("receipt=%+v err=%v shown=%d", got, err, shown)
	}
}

func TestPresentN1ReviewOutcomeCanceledDoesNotShowOrRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	shown := 0
	_, err := presentN1ReviewOutcome(ctx, api.ReviewReceipt{Outcome: api.UC01OutcomeAccepted}, nil, func(context.Context, string) error {
		shown++
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "do not resubmit this decision") || shown != 0 {
		t.Fatalf("err=%v shown=%d", err, shown)
	}
}

func TestN1ReviewCancelIsNoVote(t *testing.T) {
	for _, test := range []struct {
		name      string
		response  int
		connected bool
		want      bool
	}{
		{name: "cancel button", response: 1000, connected: true, want: true},
		{name: "escape or close", response: -1001, connected: true, want: true},
		{name: "disconnected cancel", response: 1000},
		{name: "other response", response: 1003, connected: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := n1ReviewCancelled(test.response, test.connected); got != test.want {
				t.Fatalf("cancelled = %v, want %v", got, test.want)
			}
		})
	}
}

func TestPresentN1ReviewNoVoteSkipsResultPrompt(t *testing.T) {
	shown := 0
	_, err := presentN1ReviewOutcome(t.Context(), api.ReviewReceipt{}, errN1ReviewNoVote, func(context.Context, string) error {
		shown++
		return nil
	})
	if !errors.Is(err, errN1ReviewNoVote) || shown != 0 {
		t.Fatalf("err=%v shown=%d", err, shown)
	}
}
