//go:build darwin && arm64

package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	engineercli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

func TestDarwinEngineerReviewCLIWiring(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ENGINEER_REVIEW", "1")
	engineer := contracts.AuthenticatedCaller{PrincipalId: "engineer-17", ProjectId: "project-a", Role: contracts.CallerRoleEngineer}
	receipt := contracts.ReviewReceipt{Outcome: contracts.UC01OutcomeAccepted, Reason: "typed peer receipt"}
	observed := make(chan reviewCLIBaselineObservation, 4)
	handlers := broker.UnixHandlers{}
	peer := func(_ context.Context, caller contracts.AuthenticatedCaller, command contracts.ReviewCommand) (contracts.ReviewReceipt, error) {
		observed <- reviewCLIBaselineObservation{caller: caller, command: command}
		return receipt, nil
	}
	handlers.SetEngineerReviewHandler(peer)
	socket, ctx, identities := startUC01IngressSocket(t, handlers)

	reopen := contracts.ReopenApprovedStage{}
	reopen.ApprovedRevision.StageName = "Requirements"
	reopen.ApprovedRevision.RevisionKey = "revision-3"
	reopen.ApprovedRevision.Fingerprint = "checked-fingerprint"
	cases := []struct {
		name string
		args []string
		want contracts.ReviewCommand
	}{
		{"offer", []string{"review", "offer", "--stage", "Requirements"}, contracts.ReadReviewOffer{StageName: "Requirements"}},
		{"decide", []string{"review", "decide", "--offer-id", "offer-2", "--draft-id", "draft-3", "--choice", "withhold"}, contracts.DecideReviewOffer{OfferId: "offer-2", DraftId: "draft-3", Choice: "withhold"}},
		{"reopen", []string{"review", "reopen", "--stage", "Requirements", "--revision", "revision-3", "--fingerprint", "checked-fingerprint"}, reopen},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			identities <- identityResult{caller: engineer}
			var output bytes.Buffer
			if err := engineercli.RunUnixReview(ctx, tc.args, socket, &output); err != nil {
				t.Fatalf("run protected review: %v", err)
			}
			var gotReceipt contracts.ReviewReceipt
			if err := json.Unmarshal(output.Bytes(), &gotReceipt); err != nil || !reflect.DeepEqual(gotReceipt, receipt) {
				t.Fatalf("receipt = %#v, error = %v; want %#v", gotReceipt, err, receipt)
			}
			select {
			case got := <-observed:
				if !reflect.DeepEqual(got, reviewCLIBaselineObservation{caller: engineer, command: tc.want}) {
					t.Fatalf("peer observation = %#v, want caller %#v and command %#v", got, engineer, tc.want)
				}
			default:
				t.Fatal("protected review did not call the typed peer")
			}
		})
	}

	var output bytes.Buffer
	if err := engineercli.RunUnixReview(ctx, []string{"review", "decide", "--choice", "other"}, socket, &output); err == nil {
		t.Fatal("invalid decision was accepted")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := engineercli.RunUnixReview(canceled, cases[0].args, socket, &output); err == nil {
		t.Fatal("canceled review was accepted")
	}
	if len(observed) != 0 || output.Len() != 0 {
		t.Fatal("invalid or canceled review produced an effect")
	}

	t.Setenv("SYSENG_ENABLE_ENGINEER_REVIEW", "")
	disabled := broker.UnixHandlers{}
	disabled.SetEngineerReviewHandler(peer)
	disabledSocket, disabledCtx, disabledIdentities := startUC01IngressSocket(t, disabled)
	disabledIdentities <- identityResult{caller: engineer}
	if err := engineercli.RunUnixReview(disabledCtx, cases[0].args, disabledSocket, &output); err == nil {
		t.Fatal("review endpoint accepted a request with its feature flag off")
	}
	if len(observed) != 0 || output.Len() != 0 {
		t.Fatal("disabled review produced an effect")
	}
}
