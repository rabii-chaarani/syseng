//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"io"
	"net"

	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const n1ReviewReady byte = 83

// ReviewN1 is the engineer application's private entry. No socket name,
// offer identity or vote comes from an agent request.
func ReviewN1(ctx context.Context, choose func(context.Context, api.UC01ApprovalOffer) (string, error)) (api.ReviewReceipt, error) {
	var empty api.ReviewReceipt
	if ctx == nil || ctx.Err() != nil || choose == nil {
		return empty, errNeedsUnavailable
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		return empty, errNeedsUnavailable
	}
	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", n1ReviewSocket)
	if err != nil {
		return empty, err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	bootstrap := conn.(*net.UnixConn)
	peer, current, err := pinN1Service(bootstrap, false, n1BrokerRole, n1ReviewSocket)
	if err != nil || conn.SetReadDeadline(deadline) != nil {
		return empty, errNeedsUnavailable
	}
	var ready [1]byte
	if _, err = io.ReadFull(conn, ready[:]); err != nil || ready[0] != n1ReviewReady {
		return empty, errNeedsUnavailable
	}
	link := n1Wire{ctx: ctx, conn: bootstrap, current: current}
	pin := func(c *net.UnixConn) (func() bool, error) {
		other, still, err := pinN1Service(c, false, n1BrokerRole, n1ReviewSocket)
		if err != nil || other.token != peer.token || other.process != peer.process {
			return nil, errNeedsUnavailable
		}
		return func() bool { return link.idle() && still() }, nil
	}
	exchange := func(ctx context.Context, cmd api.ReviewCommand) (api.ReviewReceipt, error) {
		return requestEngineerReview(ctx, n1ReviewSocket, cmd, pin)
	}
	return reviewN1Choice(ctx, link.idle, exchange, choose)
}

func reviewN1Choice(ctx context.Context, live func() bool, request func(context.Context, api.ReviewCommand) (api.ReviewReceipt, error), choose func(context.Context, api.UC01ApprovalOffer) (string, error)) (api.ReviewReceipt, error) {
	var empty api.ReviewReceipt
	if !live() || ctx.Err() != nil {
		return empty, errNeedsUnavailable
	}
	got, err := request(ctx, api.ReadReviewOffer{StageName: "Needs"})
	if err != nil {
		return empty, err
	}
	if got.Outcome == api.UC01OutcomeFailed && got.Offer == nil && live() {
		return got, nil
	}
	if got.Outcome != api.UC01OutcomeQuestion || got.Offer == nil || !pr.N1OfferMatches(*got.Offer) || got.FinalOffer != nil || got.ProposedScenario != nil || !live() {
		return empty, errNeedsUnavailable
	}
	cmd := api.DecideReviewOffer{OfferId: got.Offer.OfferId, DraftId: got.Offer.Draft.DraftId}
	choice, e := withN1PromptLifetime(ctx, live, func(active context.Context) (string, error) { return choose(active, *got.Offer) })
	cmd.Choice = owner.UC01Decision(choice)
	if e != nil || ctx.Err() != nil || !live() || (cmd.Choice != owner.UC01DecisionApprove && cmd.Choice != owner.UC01DecisionWithhold) {
		return empty, errNeedsUnavailable
	}
	return request(ctx, cmd)
}
