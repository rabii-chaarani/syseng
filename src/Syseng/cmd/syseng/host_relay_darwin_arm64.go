//go:build darwin && arm64

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/rabii-chaarani/syseng/src/Syseng/agentHostProfile"
)

func relayHostSession(ctx context.Context, cancel context.CancelFunc, brokerChild *nativeChild, adapterInput io.ReadCloser, adapterOutput io.WriteCloser, observe agentHostProfile.MCPToolCallObserver) error {
	relayDone := make(chan error, 1)
	go func() {
		relayDone <- agentHostProfile.RelayMCP(ctx, os.Stdin, os.Stdout, adapterInput, adapterOutput, observe)
	}()
	select {
	case relayErr := <-relayDone:
		if exited, err := pollNativeChild(brokerChild); exited && ctx.Err() == nil {
			cancel()
			return errors.Join(unexpectedBrokerExit(err), relayErr)
		}
		cancel()
		return relayErr
	case err := <-brokerChild.done:
		brokerChild.waited, brokerChild.waitErr = true, err
		if ctx.Err() == nil {
			cancel()
			return errors.Join(unexpectedBrokerExit(err), <-relayDone)
		}
		return <-relayDone
	case <-ctx.Done():
		cancel()
		return <-relayDone
	}
}

func unexpectedBrokerExit(err error) error {
	if err == nil {
		return errors.New("native broker child exited before the host session ended")
	}
	return fmt.Errorf("native broker child exited before the host session ended: %w", err)
}
