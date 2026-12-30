//go:build darwin && arm64

package main

import (
	"context"
	"net"
	"os"

	"github.com/rabii-chaarani/syseng/src/Syseng/agentHostProfile"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
)

func newHostObserver(config broker.NativeGoSourceConfig) (agentHostProfile.MCPToolCallObserver, error) {
	dialer := &net.Dialer{}
	sender, err := agentHostProfile.NewObservationSender(func(ctx context.Context) (net.Conn, error) {
		return dialer.DialContext(ctx, "unix", config.ObservationSocket)
	})
	if err != nil {
		return nil, err
	}
	wire, err := agentHostProfile.NewObservationWire(sender, config.ProfileID, config.SessionID)
	if err != nil {
		return nil, err
	}
	writer := &observationReportWriter{w: os.Stderr}
	return func(ctx context.Context, call agentHostProfile.MCPToolCallObservation) error {
		capture, err := agentHostProfile.CaptureNativeToolCall(call)
		if err != nil {
			return err
		}
		report, err := wire.Observe(ctx, capture)
		if err != nil {
			return err
		}
		return writeObservationReport(writer, report)
	}, nil
}
