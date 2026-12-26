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
	var sig []byte
	key, err := withN1PromptLifetime(w.ctx, w.idle, func(active context.Context) (ed25519.PublicKey, error) {
		k, signature, e := prompt(active, challenge, w.idle)
		sig = signature
		return k, e
	})
	if err != nil {
		return nil, nil, errN1Link
	}
	return key, sig, nil
}

func withN1PromptLifetime[T any](ctx context.Context, live func() bool, run func(context.Context) (T, error)) (T, error) {
	active, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		poll := time.NewTicker(100 * time.Millisecond)
		defer poll.Stop()
		for {
			select {
			case <-active.Done():
				return
			case <-poll.C:
				if !live() {
					cancel()
					return
				}
			}
		}
	}()
	result, err := run(active)
	cancelled := active.Err()
	cancel()
	<-done
	if cancelled != nil {
		var zero T
		return zero, cancelled
	}
	return result, err
}
