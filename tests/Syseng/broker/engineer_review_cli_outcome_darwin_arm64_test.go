//go:build darwin && arm64

package broker_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	engineercli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

func TestDarwinEngineerReviewCLIRejectsInvalidCommands(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"review", "decide", "--offer-id", "offer", "--draft-id", "draft", "--choice", "other"}, "review choice must be approve or withhold"},
		{[]string{"review", "unknown"}, "unsupported engineer review command"},
	}
	for _, tc := range cases {
		var output bytes.Buffer
		err := engineercli.RunUnixReview(context.Background(), tc.args, "/unused-review.sock", &output)
		if err == nil || err.Error() != tc.want || output.Len() != 0 {
			t.Fatalf("args %v returned %v and output %q; want %s", tc.args, err, output.String(), tc.want)
		}
	}
}

func TestDarwinEngineerReviewCLIReportsUncertainReply(t *testing.T) {
	args := []string{"review", "decide", "--offer-id", "offer", "--draft-id", "draft", "--choice", "approve"}
	caller := contracts.AuthenticatedCaller{PrincipalId: "engineer", ProjectId: "project", Role: contracts.CallerRoleEngineer}
	for _, cancelAfterDispatch := range []bool{false, true} {
		name := "peer error"
		if cancelAfterDispatch {
			name = "client canceled after dispatch"
		}
		t.Run(name, func(t *testing.T) {
			t.Setenv("SYSENG_ENABLE_ENGINEER_REVIEW", "1")
			entered := make(chan contracts.ReviewCommand, 2)
			release := make(chan struct{})
			defer close(release)
			handlers := broker.UnixHandlers{}
			handlers.SetEngineerReviewHandler(func(_ context.Context, _ contracts.AuthenticatedCaller, command contracts.ReviewCommand) (contracts.ReviewReceipt, error) {
				entered <- command
				if cancelAfterDispatch {
					<-release
				}
				return contracts.ReviewReceipt{}, errors.New("controlled peer could not deliver a receipt")
			})
			socket, serverCtx, identities := startUC01IngressSocket(t, handlers)
			identities <- identityResult{caller: caller}
			ctx, cancel := context.WithCancel(serverCtx)
			defer cancel()
			var output bytes.Buffer
			result := make(chan error, 1)
			go func() { result <- engineercli.RunUnixReview(ctx, args, socket, &output) }()
			select {
			case command := <-entered:
				if _, ok := command.(contracts.DecideReviewOffer); !ok {
					t.Fatalf("unexpected peer command %T", command)
				}
			case <-serverCtx.Done():
				t.Fatal("review decision did not reach the peer")
			}
			if cancelAfterDispatch {
				cancel()
			}
			select {
			case err := <-result:
				if err == nil || !strings.Contains(err.Error(), "engineer review outcome is unavailable") || output.Len() != 0 {
					t.Fatalf("uncertain review returned %v and output %q", err, output.String())
				}
				if cancelAfterDispatch && !errors.Is(err, context.Canceled) {
					t.Fatalf("expected canceled outcome, got %v", err)
				}
			case <-serverCtx.Done():
				t.Fatal("review client did not return")
			}
			if len(entered) != 0 {
				t.Fatal("review client retried the decision")
			}
		})
	}
}
