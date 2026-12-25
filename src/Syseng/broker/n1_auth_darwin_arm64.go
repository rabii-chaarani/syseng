//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"crypto/ed25519"
	"time"
)

// N1ConsentPrompt handles one challenge inside the signed engineer process.
// The public key and detached proof return only on the original connection.
type N1ConsentPrompt func(context.Context, [32]byte, func() bool) (ed25519.PublicKey, []byte, error)

func (w *n1Wire) authorize(prompt N1ConsentPrompt) ([32]byte, error) {
	if prompt == nil {
		return [32]byte{}, errN1Link
	}
	challenge, err := w.begin()
	if err != nil || !w.idle() {
		return [32]byte{}, errN1Link
	}
	key, sig, err := w.prompt(challenge, prompt)
	if err != nil || !w.idle() {
		return [32]byte{}, errN1Link
	}
	return w.submit(key, sig)
}

func (w *n1Wire) prompt(challenge [32]byte, prompt N1ConsentPrompt) (ed25519.PublicKey, []byte, error) {
	ctx, cancel := context.WithCancel(w.ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		poll := time.NewTicker(100 * time.Millisecond)
		defer poll.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-poll.C:
				if !w.idle() {
					cancel()
					return
				}
			}
		}
	}()
	key, sig, err := prompt(ctx, challenge, w.idle)
	cancelled := ctx.Err() != nil
	cancel()
	<-done
	if cancelled || err != nil {
		return nil, nil, errN1Link
	}
	return key, sig, nil
}
