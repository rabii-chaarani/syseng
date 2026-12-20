package modeladapter_test

import (
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestRunEchoesEvidenceExchangeWithoutSharingIt(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "exchange-project", SnapshotId: "snapshot-a"}
	otherScope := contracts.EvidenceScope{ProjectId: scope.ProjectId, SnapshotId: "snapshot-b"}
	root := writeEvidenceFixture(t, map[string]string{
		"model/system_model.sysml": "package ExchangeFixture { item def Root; }\n",
	})

	tests := []struct {
		name        string
		call        contracts.ModelEvidenceCall
		wantScope   contracts.EvidenceScope
		wantBlocked bool
		wantLoaded  bool
	}{
		{
			name: "load",
			call: contracts.ModelEvidenceCall{
				Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationLoad,
				Exchange: &contracts.EvidenceExchange{InvocationId: "invocation-load", RequestId: "request-load"},
			},
			wantScope:  scope,
			wantLoaded: true,
		},
		{
			name: "validate",
			call: contracts.ModelEvidenceCall{
				Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationValidate,
				Exchange: &contracts.EvidenceExchange{InvocationId: "invocation-validate", RequestId: "request-validate"},
			},
			wantScope: scope,
		},
		{
			name: "scope blocker",
			call: contracts.ModelEvidenceCall{
				Scope: otherScope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationLoad,
				Exchange: &contracts.EvidenceExchange{InvocationId: "invocation-blocked", RequestId: "request-blocked"},
			},
			wantScope:   otherScope,
			wantBlocked: true,
		},
		{
			name: "legacy uncorrelated validation",
			call: contracts.ModelEvidenceCall{
				Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationValidate,
			},
			wantScope: scope,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantExchange := contracts.EvidenceExchange{}
			if tt.call.Exchange != nil {
				wantExchange = *tt.call.Exchange
			}

			result := runEvidenceCall(t, root, scope, tt.call)
			if result.Scope != tt.wantScope {
				t.Fatalf("result scope = %+v, want %+v", result.Scope, tt.wantScope)
			}
			if tt.wantBlocked {
				if result.Blocker == nil || *result.Blocker == "" || result.Resolved != nil || result.Diagnostics != nil {
					t.Fatalf("scope mismatch did not remain a scoped blocker: %+v", result)
				}
			} else if result.Blocker != nil || result.Diagnostics != nil || (tt.wantLoaded && result.Resolved == nil) {
				t.Fatalf("model evidence operation did not succeed: %+v", result)
			}

			if tt.call.Exchange == nil {
				if result.Exchange != nil {
					t.Fatalf("legacy call returned an exchange: %+v", result.Exchange)
				}
				return
			}
			if result.Exchange == nil || result.Exchange == tt.call.Exchange || *result.Exchange != wantExchange {
				t.Fatalf("result did not echo an independent exchange copy: got=%+v want=%+v", result.Exchange, wantExchange)
			}
			tt.call.Exchange.RequestId = "mutated-after-response"
			if *result.Exchange != wantExchange {
				t.Fatalf("result exchange changed with its input: got=%+v want=%+v", result.Exchange, wantExchange)
			}
		})
	}
}
