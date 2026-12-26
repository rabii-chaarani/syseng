package broker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"path/filepath"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// RequestUnixEngineerReview sends one review command to the protected broker.
func RequestUnixEngineerReview(ctx context.Context, socket string, command contracts.ReviewCommand) (contracts.ReviewReceipt, error) {
	return requestEngineerReview(ctx, socket, command, nil)
}
func requestEngineerReview(ctx context.Context, socket string, command contracts.ReviewCommand, pin func(*net.UnixConn) (func() bool, error)) (contracts.ReviewReceipt, error) {
	var empty contracts.ReviewReceipt
	if ctx == nil || !filepath.IsAbs(socket) {
		return empty, errors.New("engineer review requires a context and an absolute broker socket path")
	}
	var operation string
	switch command.(type) {
	case contracts.ReadReviewOffer, *contracts.ReadReviewOffer:
		operation = "offer"
	case contracts.DecideReviewOffer, *contracts.DecideReviewOffer:
		operation = "decide"
	case contracts.ReopenApprovedStage, *contracts.ReopenApprovedStage:
		operation = "reopen"
	default:
		return empty, errors.New("unsupported engineer review command")
	}
	request, err := json.Marshal(command)
	if err != nil {
		return empty, err
	}
	if string(request) == "null" {
		return empty, errors.New("engineer review command is nil")
	}
	payload, err := json.Marshal(struct {
		Operation string          `json:"operation"`
		Request   json.RawMessage `json:"request"`
	}{Operation: operation, Request: request})
	if err != nil {
		return empty, err
	}

	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "unix", socket)
	if err != nil {
		return empty, err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	var current func() bool
	if pin != nil {
		current, err = pin(conn.(*net.UnixConn))
		if err != nil || current == nil || !current() || ctx.Err() != nil {
			return empty, errors.New("review process unavailable")
		}
	}
	if err := json.NewEncoder(conn).Encode(unixRequest{Channel: "engineer.review", Payload: payload}); err != nil {
		return empty, unavailableReviewOutcome(ctx, err)
	}
	var response unixReply
	if err := json.NewDecoder(conn).Decode(&response); err != nil {
		return empty, unavailableReviewOutcome(ctx, err)
	}
	if current != nil && (!current() || ctx.Err() != nil) {
		return empty, unavailableReviewOutcome(ctx, errors.New("review session changed"))
	}
	switch response.Error {
	case "":
	case "invalid Unix request", "peer identity unavailable", "channel is unavailable to this peer":
		return empty, fmt.Errorf("engineer review ingress refused: %s", response.Error)
	default:
		return empty, unavailableReviewOutcome(ctx, errors.New(response.Error))
	}
	var receipt *contracts.ReviewReceipt
	if err := json.Unmarshal(response.Payload, &receipt); err != nil {
		return empty, unavailableReviewOutcome(ctx, err)
	}
	if receipt == nil || receipt.Outcome == "" {
		return empty, unavailableReviewOutcome(ctx, errors.New("missing typed review receipt"))
	}
	return *receipt, nil
}

func unavailableReviewOutcome(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return fmt.Errorf("engineer review outcome is unavailable: %w", err)
}
