package broker

import (
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func TestManagedNativeNeedsBinding(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_NATIVE_DESIGN", "1")
	call := api.DesignCall{Draft: &owner.DraftProposal{StageName: "Needs", BaseRevision: "snapshot", Files: []bc.SourceFile{{Path: "model/system_model.sysml", Contents: "package Pump;"}}}}
	for _, enabled := range []string{"0", "1"} {
		t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", enabled)
		op, got, err := managedFingerprint(call)
		if enabled == "0" {
			if err == nil {
				t.Fatal("disabled draft admitted")
			}
			continue
		}
		want, e := observationwire.NativeDesignFingerprint(call)
		if e != nil {
			t.Fatal(e)
		}
		if err != nil || op != observationwire.DesignOperation || got != want {
			t.Fatalf("managed gateway did not bind the native draft fingerprint: %v", err)
		}
	}
}

func TestNativeReviewDisconnectSupervision(t *testing.T) {
	h := UnixHandlers{dedicatedNeedsReview: &nativeNeeds{}}
	if !h.superviseRequest("engineer.review") {
		t.Fatal("engineer review outlives the disconnected peer")
	}
}

func TestNativeNeedsConcurrentSubmission(t *testing.T) {
	var n nativeNeeds
	n.mu.Lock()
	defer n.mu.Unlock()
	report := api.AttemptReport{AttemptId: "second"}
	got, err := n.submit(t.Context(), nil, api.DesignCall{}, report, nil)
	if err != errNeedsUnavailable || got.AttemptId != "second" || len(got.EffectOutcomes) != 0 || n.spent || n.transaction != nil {
		t.Fatal("overlapping submission entered the writer")
	}
}
