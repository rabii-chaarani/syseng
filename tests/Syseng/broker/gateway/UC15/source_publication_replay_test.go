package verification_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC05GatewayRetiresPublicationBeforeAnyReplayWork(t *testing.T) {
	t.Run("concurrent handle copy", func(t *testing.T) {
		admitted, _, current := admitSourceReply(t, func() bool { return true })
		fence := happyPublicationFence(current)
		entered, finish := make(chan struct{}), make(chan struct{})
		defer close(finish)
		first := make(chan error, 1)
		go func() {
			_, err := admitted.Publish(t.Context(), stageSourceReply(), fence, func(context.Context, []byte) error {
				close(entered)
				<-finish
				return nil
			})
			first <- err
		}()
		select {
		case <-entered:
		case err := <-first:
			t.Fatalf("first write did not enter the fence: %v", err)
		case <-time.After(5 * time.Second):
			t.Fatal("first write did not enter the fence")
		}
		copy := *admitted
		assertSourceReplayDoesNoWork(t, &copy, current)
		finish <- struct{}{}
		if err := <-first; err != nil {
			t.Fatalf("first write failed: %v", err)
		}
	})
	t.Run("canceled first use", func(t *testing.T) {
		admitted, _, current := admitSourceReply(t, func() bool { return true })
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := admitted.Publish(ctx, stageSourceReply(), happyPublicationFence(current), forbiddenSourceWrite); !errors.Is(err, context.Canceled) {
			t.Fatalf("first canceled use returned %v", err)
		}
		assertSourceReplayDoesNoWork(t, admitted, current)
	})
	t.Run("uncertain first write", func(t *testing.T) {
		admitted, _, current := admitSourceReply(t, func() bool { return true })
		failure := errors.New("write did not confirm the full frame")
		_, err := admitted.Publish(t.Context(), stageSourceReply(), happyPublicationFence(current), func(context.Context, []byte) error {
			return failure
		})
		if !errors.Is(err, failure) {
			t.Fatalf("first write reported %v", err)
		}
		assertSourceReplayDoesNoWork(t, admitted, current)
	})
}

func happyPublicationFence(current brokercontracts.StoredAttemptPolicy) scopedFence {
	return func(ctx context.Context, _ contracts.AgentAttempt, use func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error) {
		return true, use(ctx, current)
	}
}

func assertSourceReplayDoesNoWork(t *testing.T, admitted *operationgateway.SourcePublication, current brokercontracts.StoredAttemptPolicy) {
	t.Helper()
	var reads, writes atomic.Int32
	fence := scopedFence(func(ctx context.Context, _ contracts.AgentAttempt, use func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error) {
		reads.Add(1)
		return true, use(ctx, current)
	})
	done := make(chan error, 1)
	go func() {
		_, err := admitted.Publish(t.Context(), stageSourceReply(), fence, func(context.Context, []byte) error {
			writes.Add(1)
			return nil
		})
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || reads.Load() != 0 || writes.Load() != 0 {
			t.Fatalf("replay touched the policy reader %d time(s) and writer %d time(s), error %v", reads.Load(), writes.Load(), err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("replay did not retire promptly")
	}
}
