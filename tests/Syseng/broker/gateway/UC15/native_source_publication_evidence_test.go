package verification_test

import (
	"context"
	"errors"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC05GatewayRetainsUnconfirmedNativeDisposition(t *testing.T) {
	admitted, _, current := admitSourceReply(t, func() bool { return true })
	current.PolicyRevision = "equivalent-current"
	fence := scopedFence(func(ctx context.Context, _ contracts.AgentAttempt, use func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error) {
		return true, use(ctx, current)
	})
	uncertain := errors.New("protected connection closed mid-frame")
	outcome, err := admitted.PublishNative(t.Context(), stageSourceReply(), fence, func(context.Context, []byte) (operationgateway.SourceWriteDisposition, error) {
		return operationgateway.SourceWriteDisposition{Attempted: true}, uncertain
	})
	proof := admitted.Evidence()
	if outcome != "" || !errors.Is(err, uncertain) || proof.AdmittedRevision != "policy-1" ||
		proof.CurrentRevision != current.PolicyRevision || !proof.Write.Attempted || proof.Write.Confirmed {
		t.Fatalf("native uncertain outcome = %q, error %v, evidence %+v", outcome, err, proof)
	}
}
