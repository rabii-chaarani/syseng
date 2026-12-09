//go:build darwin && arm64

package verification_test

import (
	"slices"
	"testing"

	broker "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	syseng "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC05PortableOwnerConsumesActualModelFacts(t *testing.T) {
	const entry = "model/feature_gate.sysml"
	root := t.TempDir()
	writeNativeContractFixture(t, root, entry, `package feature_gate {
    private import ScalarValues::Boolean;
    package logic {
        calc def ready {
            in attribute left : Boolean;
            in attribute right : Boolean;
            return attribute result : Boolean = left and right;
        }
    }
    package app {
        private import feature_gate::logic::ready;
        calc def choose {
            in attribute left : Boolean;
            in attribute right : Boolean;
            return attribute result : Boolean = ready(left, right);
        }
    }
}`)
	selection := broker.BoundModelSelection{
		Scope:      broker.EvidenceScope{ProjectId: "native-contract", SnapshotId: "feature-gate"},
		ModelEntry: entry,
	}
	for _, backend := range []struct {
		language   string
		extensions []string
	}{
		{"Rust", []string{".rs"}},
		{"TypeScript", []string{".ts"}},
		{"JavaScript", []string{".d.mts", ".mjs"}},
	} {
		t.Run(backend.language, func(t *testing.T) {
			reply := runUC05PortableModelOwner(t, root, selection, backend.language)
			var expected, observed []string
			for _, part := range []string{"feature_gate/app/choose", "feature_gate/logic/ready"} {
				for _, extension := range backend.extensions {
					expected = append(expected, part+extension)
				}
			}
			for _, file := range reply.Files {
				observed = append(observed, file.Path)
			}
			slices.Sort(observed)
			if !slices.Equal(observed, expected) || reply.Incomplete || len(reply.RemainingImplementation) != 0 || len(reply.Blockers) != 0 {
				t.Fatalf("actual source facts produced %#v, want paths %v", reply, expected)
			}
		})
	}
}

func runUC05PortableModelOwner(t *testing.T, root string, selection broker.BoundModelSelection, language string) syseng.SourceGenerationReply {
	t.Helper()
	requests, results := make(chan broker.ModelEvidenceCall, 1), make(chan broker.ModelEvidenceResult, 1)
	adapter := modeladapter.Adapter{SysML: nativeContractSysML, Scope: selection.Scope, SnapshotRoot: root}
	go func() { _ = adapter.Run(t.Context(), broker.ModelEvidencePort{Request: requests, Result: results}) }()
	ports := newUC05OwnerPorts()
	dispatch := uc05Dispatch("native-contract", language, selection, nil)
	dispatch.Caller = nativeContractCaller()
	dispatch.Request = syseng.GenerateSource{TargetLanguage: language,
		Model: syseng.ModelSelection{SnapshotKey: "provider-fixture", ModelEntry: selection.ModelEntry}}
	ports.dispatch <- dispatch
	done := startUC05Owner(t.Context(), ports, &uc05ExchangeAllocator{invocationID: dispatch.InvocationId})
	requests <- *uc05Receive(t, ports.modelRequests)
	observed := uc05Receive(t, results)
	ports.modelEvidence <- &observed
	if err := uc05Receive(t, done); err != nil {
		t.Fatalf("owner rejected actual ModelAdapter reply %#v: %v", observed, err)
	}
	return uc05Reply(t, uc05Receive(t, ports.staged))
}
