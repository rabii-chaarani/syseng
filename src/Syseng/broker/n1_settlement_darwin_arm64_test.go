//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"errors"
	"testing"

	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestN1ReviewSurvivesUnconfirmedReply(t *testing.T) {
	for _, mode := range []string{"lost-ack", "cleanup", "validation", "no-commit", "no-offer", "stale", "cancelled"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			n := &nativeNeeds{spent: true}
			if mode == "validation" {
				n.failure = &needsFailure{}
			} else if mode != "no-offer" {
				n.transaction = func(context.Context, api.AuthenticatedCaller, func(*dc.CheckedReview) api.ReviewReceipt) (api.ReviewReceipt, error) {
					t.Fatal("review entered from agent")
					return api.ReviewReceipt{}, nil
				}
			}
			if mode == "cancelled" {
				cancel()
			}
			w := &nativeSourceWriter{editCommitted: mode != "no-commit", attempted: true, confirmed: mode == "cleanup"}
			original := errors.New("postcommit failure")
			var events []string
			stage := n1ReviewTransition{retire: func() { events = append(events, "retire") }, notify: func() error { events = append(events, "notify"); return nil }}
			verify := func(ctx context.Context, run func() error) error {
				if len(events) != 1 || events[0] != "retire" {
					t.Fatal("agent route still open")
				}
				if mode == "stale" {
					return errNeedsUnavailable
				}
				return run()
			}
			ready, err := stage.finish(ctx, n, w, original, verify)
			want := mode == "lost-ack" || mode == "cleanup" || mode == "validation"
			if ready != want || !errors.Is(err, original) || w.confirmed != (mode == "cleanup") || (len(events) == 2) != want {
				t.Fatal("incorrect handoff", ready, events, err)
			}
		})
	}
}
