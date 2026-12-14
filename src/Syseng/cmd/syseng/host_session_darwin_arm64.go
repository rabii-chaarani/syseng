//go:build darwin && arm64

package main

import (
	"context"
	"errors"
	"os"
)

func (session *hostSession) run(parent context.Context) (resultErr error) {
	sessionCtx, cancel := context.WithCancel(parent)
	children := &nativeHostChildren{cancel: cancel}
	defer func() {
		if err := cleanupNativeHostChildren(children); err == nil {
			_ = os.RemoveAll(session.socketDirectory)
		} else {
			resultErr = errors.Join(resultErr, err)
		}
	}()
	if err := startNativeHostAdapter(children, sessionCtx, session); err != nil {
		return err
	}
	session.config.AdapterPID = nativeChildPID(children.adapter)
	if session.config.AdapterPID <= 0 || session.config.AdapterPID == session.config.HostPID {
		return errors.New("native adapter process identity is invalid")
	}
	if err := startNativeHostBroker(children, sessionCtx, session); err != nil {
		return err
	}
	observe, err := newHostObserver(session.config)
	if err != nil {
		return err
	}
	relayErr := relayHostSession(sessionCtx, cancel, children.broker, children.adapterInput, children.adapterOutput, observe)
	if relayErr == context.Canceled {
		return nil
	}
	return relayErr
}
