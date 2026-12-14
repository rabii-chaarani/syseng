package verification_test

import (
	"context"
	"errors"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC05GatewayPublishesItsCheckedReplySnapshot(t *testing.T) {
	admitted, _, current := admitSourceReply(t, func() bool { return true })
	staged := stageSourceReply()
	fence := scopedFence(func(ctx context.Context, _ contracts.AgentAttempt, use func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error) {
		staged.Reply.(contracts.SourceGenerationReply).Files[0].Contents = "changed after the checked snapshot"
		return true, use(ctx, current)
	})
	outcome, err := admitted.Publish(t.Context(), staged, fence, func(_ context.Context, payload []byte) error {
		if string(payload) != scopedReplyJSON {
			return errors.New("writer received bytes other than the verified reply")
		}
		return nil
	})
	if outcome != "effect produced" || err != nil {
		t.Fatalf("release of the verified snapshot returned %q, %v", outcome, err)
	}
}

func TestUC05GatewayHonorsAdmissionAndFenceCancellation(t *testing.T) {
	t.Run("admission lifetime ends", func(t *testing.T) {
		gateway, dispatch, _, reads := fixturePublication(t, func() bool { return true })
		lifetime, cancel := context.WithCancel(t.Context())
		defer cancel()
		admitted, _, err := gateway.AdmitSourcePublication(lifetime, dispatch.Attempt, dispatch, sourceInvocation)
		if err != nil || admitted == nil {
			t.Fatalf("admission failed: %v", err)
		}
		assertPolicySelection(t, <-reads, dispatch.Attempt)
		cancel()
		fence := scopedFence(func(context.Context, contracts.AgentAttempt, func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error) {
			return false, errors.New("expired admission reached fence")
		})
		if outcome, err := admitted.Publish(t.Context(), stageSourceReply(), fence, forbiddenSourceWrite); outcome != "" || !errors.Is(err, context.Canceled) {
			t.Fatalf("expired admission publication = %q, %v", outcome, err)
		}
	})
	t.Run("fence context ends", func(t *testing.T) {
		admitted, _, current := admitSourceReply(t, func() bool { return true })
		fence := scopedFence(func(ctx context.Context, _ contracts.AgentAttempt, use func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error) {
			fenced, cancel := context.WithCancel(ctx)
			cancel()
			return true, use(fenced, current)
		})
		if outcome, err := admitted.Publish(t.Context(), stageSourceReply(), fence, forbiddenSourceWrite); outcome != "" || !errors.Is(err, context.Canceled) {
			t.Fatalf("expired fence publication = %q, %v", outcome, err)
		}
	})
}
