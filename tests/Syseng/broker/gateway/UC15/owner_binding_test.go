package verification_test

import (
	"context"
	"testing"
	"time"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestUC15AdmissionRequiresObservedTypedRequest(t *testing.T) {
	for _, test := range []struct {
		name    string
		request contracts.AgentCall
	}{
		{
			name:    "different fields",
			request: contracts.ValidateDrafts{ExaminationId: "exam-2", Drafts: modelvalue.Nonempty[string]{"model/system_model.sysml"}},
		},
		{name: "different operation", request: contracts.GenerateComponentStructure{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			observed := agentAttempt("binding-check", "syseng")
			policy := storedPolicy(observed, true)
			gateway, host, reports, selections := ownerFor(t, observed, &brokercontracts.ProjectRecordsResult{Policy: &policy}, true)
			dispatch := agentDispatch(observed)
			dispatch.Request = test.request
			if err := gateway.HandleAttempt(ctx, host, dispatch, nil); err != nil {
				t.Fatal(err)
			}
			select {
			case request := <-selections:
				t.Fatalf("a request outside the observed binding read policy: %#v", request)
			default:
			}
			select {
			case report := <-reports:
				if report.AttemptId != observed.AttemptId || report.Decision == "passed" || len(report.EffectOutcomes) != 0 {
					t.Fatalf("unbound request was not denied: %#v", report)
				}
			default:
				t.Fatal("the gateway did not report the unbound attempt")
			}
		})
	}
}
