package verification_test

import (
	"context"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestSourcePublicationRejectsInvalidInvocationBeforeWrongOperation(t *testing.T) {
	valid := new(gateway.OperationGateway)
	observation := contracts.AgentAttempt{AttemptId: "known-attempt"}
	for _, tc := range []struct {
		name  string
		gate  *gateway.OperationGateway
		ctx   context.Context
		token string
	}{
		{"nil context", valid, nil, "invocation"},
		{"nil gateway", nil, context.Background(), "invocation"},
		{"empty invocation", valid, context.Background(), ""},
		{"invalid UTF-8 invocation", valid, context.Background(), "\xff"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			admission, report, err := tc.gate.AdmitSourcePublication(tc.ctx, observation,
				contracts.AgentDispatch{Request: contracts.DesignCall{}}, tc.token)
			if admission != nil || err == nil || report.AttemptId != observation.AttemptId || report.Decision != "" {
				t.Fatalf("invalid input must fail before modeling operation: admission=%v report=%+v err=%v", admission, report, err)
			}
		})
	}
}
