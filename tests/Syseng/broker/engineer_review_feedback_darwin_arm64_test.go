//go:build darwin && arm64

package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	engineercli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

func TestDarwinEngineerReviewFeedbackCLIWireRoundTrip(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ENGINEER_REVIEW", "1")
	engineer := contracts.AuthenticatedCaller{PrincipalId: "engineer-feedback", ProjectId: "project-feedback", Role: contracts.CallerRoleEngineer}
	revision := contracts.UC01RevisionBinding{StageName: "Requirements", RevisionKey: "current-revision", Fingerprint: "sha256:current"}
	receipt := contracts.ReviewReceipt{Outcome: contracts.UC01OutcomeAccepted, Reason: "feedback recorded", EarlierRevision: &revision}
	type observation struct {
		caller  contracts.AuthenticatedCaller
		command contracts.ReviewCommand
	}
	observed := make(chan observation, 3)
	handlers := broker.UnixHandlers{}
	handlers.SetEngineerReviewHandler(func(_ context.Context, caller contracts.AuthenticatedCaller, command contracts.ReviewCommand) (contracts.ReviewReceipt, error) {
		observed <- observation{caller: caller, command: command}
		return receipt, nil
	})
	socket, ctx, identities := startUC01IngressSocket(t, handlers)

	for _, tc := range []struct {
		kind    dc.UC01FeedbackKind
		earlier string
	}{
		{kind: dc.UC01FeedbackKindClearCorrection},
		{kind: dc.UC01FeedbackKindUnresolvedDecision},
		{kind: dc.UC01FeedbackKindAffectsEarlierApproval, earlier: "offer-upstream"},
	} {
		t.Run(string(tc.kind), func(t *testing.T) {
			args := []string{"review", "decide", "--offer-id", "offer-withheld", "--draft-id", "draft-current", "--choice", "withhold", "--feedback-kind", string(tc.kind)}
			want := contracts.DecideReviewOffer{OfferId: "offer-withheld", DraftId: "draft-current", Choice: dc.UC01DecisionWithhold, FeedbackKind: tc.kind}
			if tc.earlier != "" {
				args = append(args, "--earlier-offer-id", tc.earlier)
				earlier := tc.earlier
				want.EarlierOfferId = &earlier
			}
			identities <- identityResult{caller: engineer}
			var output bytes.Buffer
			if err := engineercli.RunUnixReview(ctx, args, socket, &output); err != nil {
				t.Fatalf("run review feedback: %v", err)
			}
			var gotReceipt contracts.ReviewReceipt
			if err := json.Unmarshal(output.Bytes(), &gotReceipt); err != nil || !reflect.DeepEqual(gotReceipt, receipt) {
				t.Fatalf("receipt = %#v, error = %v; want %#v", gotReceipt, err, receipt)
			}
			select {
			case got := <-observed:
				if got.caller != engineer || !reflect.DeepEqual(got.command, want) {
					t.Fatalf("wire observation = %#v, want caller %#v and command %#v", got, engineer, want)
				}
			default:
				t.Fatal("protected feedback did not reach the typed Unix peer")
			}
		})
	}
	for _, tc := range []struct {
		name    string
		request string
	}{
		{"unknown kind", `{"offerId":"offer-withheld","draftId":"draft-current","choice":"withhold","feedbackKind":"other"}`},
		{"null kind", `{"offerId":"offer-withheld","draftId":"draft-current","choice":"withhold","feedbackKind":null}`},
		{"duplicate kind", `{"offerId":"offer-withheld","draftId":"draft-current","choice":"withhold","feedbackKind":"clearCorrection","feedbackKind":"unresolvedDecision"}`},
		{"null earlier offer", `{"offerId":"offer-withheld","draftId":"draft-current","choice":"withhold","feedbackKind":"affectsEarlierApproval","earlierOfferId":null}`},
		{"earlier offer with correction", `{"offerId":"offer-withheld","draftId":"draft-current","choice":"withhold","feedbackKind":"clearCorrection","earlierOfferId":"offer-upstream"}`},
		{"feedback mixed with scenario", `{"offerId":"offer-withheld","draftId":"draft-current","choice":"withhold","feedbackKind":"clearCorrection","scenarioDecision":{"agreed":false,"reviewedTerms":{"revision":{"stageName":"Needs","revisionKey":"r1","fingerprint":"f1"},"scenario":{"scenarioName":"Initial"},"baseSnapshotId":"base","modelEntry":"model","overlaySnapshotId":"overlay","closureFingerprint":"closure","boundInputs":"inputs","expectedBehaviour":"expected"}}}`},
		{"feedback mixed with final", `{"offerId":"offer-withheld","draftId":"draft-current","choice":"withhold","feedbackKind":"clearCorrection","finalConfirmation":{"architectureReviewed":true,"expectedBehaviourConfirmed":true,"simplicityConfirmed":true}}`},
		{"feedback with approval", `{"offerId":"offer-withheld","draftId":"draft-current","choice":"approve","feedbackKind":"clearCorrection"}`},
	} {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			identities <- identityResult{caller: engineer}
			reply := exchangeIPC(t, ctx, socket, ipcEngineerReview, json.RawMessage(`{"operation":"decide","request":`+tc.request+`}`))
			if reply.Error == "" {
				t.Fatal("invalid feedback request was accepted")
			}
			select {
			case got := <-observed:
				t.Fatalf("invalid feedback reached the typed peer: %+v", got)
			default:
			}
		})
	}
}
