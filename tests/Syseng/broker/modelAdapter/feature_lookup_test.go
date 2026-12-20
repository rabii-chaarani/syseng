package modeladapter_test

import (
	"slices"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestPinnedFeatureLookup(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_FEATURE_LOOKUP", "1")
	scope := bc.EvidenceScope{ProjectId: "project", SnapshotId: "snapshot"}
	root := writeEvidenceFixture(t, map[string]string{
		"model/library.sysml": "package Lib { private import ScalarValues::*; action def Base { out attribute expected : String; action work; } }",
		"model/entry.sysml":   "package Main { private import Lib::Base; action def Run :> Base { action nextStep; } } package Other { action def Run; }",
	})
	exchange := bc.EvidenceExchange{InvocationId: "i", RequestId: "r"}
	for _, tc := range []struct {
		key   string
		count int
	}{{"Run", 2}, {"Main::Run", 1}, {"Lib::Base::work", 1}, {"Absent", 0}} {
		t.Run(tc.key, func(t *testing.T) {
			call := bc.ModelEvidenceCall{Scope: scope, ModelEntry: "model/entry.sysml", Operation: bc.ModelEvidenceOperationInspectFeatures, FeatureSelection: &tc.key, Exchange: &exchange}
			got := runEvidenceCall(t, root, scope, call)
			if got.Blocker != nil {
				t.Fatal(*got.Blocker)
			}
			if got.Scope != scope || got.Exchange == nil || *got.Exchange != exchange || got.FeatureLookupComplete == nil || !*got.FeatureLookupComplete || len(got.Features) != tc.count {
				t.Fatalf("unexpected lookup %+v", got)
			}
			for _, feature := range got.Features {
				if feature.SelectionKey != tc.key || len(feature.Actions) == 0 || len(feature.Outcomes)+len(feature.Relations)+len(feature.Functions) != 0 || len(feature.Gaps) == 0 {
					t.Fatalf("unsupported facts %+v", feature)
				}
				if tc.key == "Main::Run" && !slices.Equal(feature.Actions, []string{"Main::Run", "Main::Run::nextStep", "Lib::Base::work"}) {
					t.Fatalf("lost qualified identities %+v", feature)
				}
			}
		})
	}
	for _, bad := range []*bc.EvidenceExchange{nil, {InvocationId: "i"}} {
		got := runEvidenceCall(t, root, scope, bc.ModelEvidenceCall{Scope: scope, ModelEntry: "model/entry.sysml", Operation: bc.ModelEvidenceOperationInspectFeatures, FeatureSelection: new("Run"), Exchange: bad})
		if got.Blocker == nil || len(got.Features) != 0 || got.FeatureLookupComplete != nil {
			t.Fatalf("unbound lookup %+v", got)
		}
	}
}

func TestFeatureLookupRefusesUnprovenFacts(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_FEATURE_LOOKUP", "1")
	scope := bc.EvidenceScope{ProjectId: "p", SnapshotId: "s"}
	root := writeEvidenceFixture(t, map[string]string{"model/entry.sysml": "package P { action def A :> Unknown; }"})
	call := bc.ModelEvidenceCall{Scope: scope, ModelEntry: "model/entry.sysml", Operation: bc.ModelEvidenceOperationInspectFeatures, Exchange: &bc.EvidenceExchange{InvocationId: "i", RequestId: "r"}}
	for _, key := range []*string{nil, new(" "), new("Absent")} {
		call.FeatureSelection = key
		got := runEvidenceCall(t, root, scope, call)
		if got.Blocker == nil || len(got.Features) != 0 || got.FeatureLookupComplete != nil {
			t.Fatalf("unproven lookup %+v", got)
		}
	}
}

func TestFeatureLookupDefaultsOff(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_FEATURE_LOOKUP", "")
	scope := bc.EvidenceScope{ProjectId: "p", SnapshotId: "s"}
	root := writeEvidenceFixture(t, map[string]string{"model/entry.sysml": "package P { action def A; }"})
	got := runEvidenceCall(t, root, scope, bc.ModelEvidenceCall{Scope: scope, ModelEntry: "model/entry.sysml", Operation: bc.ModelEvidenceOperationInspectFeatures, Exchange: &bc.EvidenceExchange{InvocationId: "i", RequestId: "r"}, FeatureSelection: new("A")})
	if got.Blocker == nil || len(got.Features) > 0 || got.FeatureLookupComplete != nil {
		t.Fatalf("lookup enabled by default %+v", got.Features)
	}
}

func TestFeatureLookupRetainsNamedActionsBesideAnonymousUsage(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_FEATURE_LOOKUP", "1")
	scope := bc.EvidenceScope{ProjectId: "p", SnapshotId: "s"}
	root := writeEvidenceFixture(t, map[string]string{"model/entry.sysml": "package Example { action def Leaf; action def Root { action : Leaf; action nextStep; perform action called : Leaf; } }"})
	for _, key := range []string{"Example::Root", "Example::Root::called"} {
		t.Run(key, func(t *testing.T) {
			got := runEvidenceCall(t, root, scope, bc.ModelEvidenceCall{Scope: scope, ModelEntry: "model/entry.sysml", Operation: bc.ModelEvidenceOperationInspectFeatures, Exchange: &bc.EvidenceExchange{InvocationId: "i", RequestId: "r"}, FeatureSelection: &key})
			if got.Blocker != nil {
				t.Fatal(*got.Blocker)
			}
			want := []string{key}
			if key == "Example::Root" {
				want = append(want, key+"::nextStep", key+"::called")
			}
			if len(got.Features) != 1 || !slices.Equal(got.Features[0].Actions, want) {
				t.Fatalf("lost named actions %+v", got.Features)
			}
		})
	}
}

func TestUnqualifiedNestedActionOnlyBlocksMatchingSelection(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_FEATURE_LOOKUP", "1")
	scope := bc.EvidenceScope{ProjectId: "p", SnapshotId: "s"}
	root := writeEvidenceFixture(t, map[string]string{"model/entry.sysml": "package Demo { action def Leaf; action def Root { action : Leaf { action nested; } } action def Unrelated; }"})
	for _, key := range []string{"Demo::Unrelated", "nested"} {
		got := runEvidenceCall(t, root, scope, bc.ModelEvidenceCall{Scope: scope, ModelEntry: "model/entry.sysml", Operation: bc.ModelEvidenceOperationInspectFeatures, Exchange: &bc.EvidenceExchange{InvocationId: "i", RequestId: "r"}, FeatureSelection: &key})
		if key == "nested" {
			if got.Blocker == nil || got.FeatureLookupComplete != nil {
				t.Fatalf("invented nested identity %+v", got)
			}
		} else if got.Blocker != nil || len(got.Features) != 1 || !slices.Equal(got.Features[0].Actions, []string{key}) {
			t.Errorf("unrelated qualified action lost %+v", got.Features)
		}
	}
}
