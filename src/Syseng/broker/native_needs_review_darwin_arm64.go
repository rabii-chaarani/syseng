package broker

import (
	"context"
	"net"
	"os"

	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func (n *nativeNeeds) activate(ctx context.Context) error {
	info, err := os.Lstat(n.socket)
	if err != nil || info.Mode()&os.ModeSocket == 0 || n.resolver.checkImage(n.token) != nil {
		return errNeedsUnavailable
	}
	if err := n.installation.controller.WithActive(ctx, func() error { return ctx.Err() }); err != nil {
		return errNeedsUnavailable
	}
	n.bound = info
	n.ready.Store(true)
	return ctx.Err()
}

func (n *nativeNeeds) live(ctx context.Context) bool {
	if !n.ready.Load() || ctx.Err() != nil || !observationwire.NativeDraftEnabled() || os.Getenv(engineerReviewEnabledEnv) != "1" {
		return false
	}
	info, err := os.Lstat(n.socket)
	return err == nil && os.SameFile(info, n.bound) && n.resolver.checkImage(n.token) == nil
}

func (n *nativeNeeds) resolve(ctx context.Context, c *net.UnixConn) (api.AuthenticatedCaller, error) {
	token, err := darwinUnixPeerToken(c)
	if err != nil || token != n.token || !n.live(ctx) {
		return api.AuthenticatedCaller{}, errNeedsUnavailable
	}
	return n.resolver.Resolve(ctx, c)
}

// Called only by the dedicated listener under writeReview's session lock.
func (n *nativeNeeds) review(ctx context.Context, caller api.AuthenticatedCaller, cmd api.ReviewCommand) (api.ReviewReceipt, error) {
	if caller != n.reviewer || !n.live(ctx) {
		return api.ReviewReceipt{}, errNeedsUnavailable
	}
	if !initialNeedsCommand(cmd) {
		return api.ReviewReceipt{Outcome: api.UC01OutcomeRejected, Reason: "command outside initial Needs review"}, nil
	}
	if n.failure != nil {
		if _, ok := cmd.(api.ReadReviewOffer); !ok {
			return api.ReviewReceipt{}, errNeedsUnavailable
		}
		return api.ReviewReceipt{Outcome: api.UC01OutcomeFailed, Reason: n.failure.reason}, nil
	}
	if n.transaction == nil {
		return api.ReviewReceipt{}, errNeedsUnavailable
	}
	return dc.NewCheckedReviewHandler(n.transaction)(ctx, caller, cmd)
}

// Feedback, reopening, scenarios and final approval require their own owners.
func initialNeedsCommand(cmd api.ReviewCommand) bool {
	switch c := cmd.(type) {
	case api.ReadReviewOffer:
		return c.StageName == "Needs"
	case api.DecideReviewOffer:
		return c.FeedbackKind == "" && c.EarlierOfferId == nil && c.ScenarioDecision == nil && c.FinalConfirmation == nil
	}
	return false
}
