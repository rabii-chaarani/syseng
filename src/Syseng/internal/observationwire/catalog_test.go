package observationwire

import (
	"errors"
	"slices"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestCatalogObservation(t *testing.T) {
	var call contracts.AgentCall
	call, err := DecodeCatalogCall("syseng_select_tests", []byte(`{"repository":{"snapshotKey":"r"},"changedPaths":["b","a","b"]}`))
	typed, ok := call.(contracts.SelectTests)
	if err != nil || !ok || typed.Repository.SnapshotKey != "r" || !slices.Equal(typed.ChangedPaths, []string{"b", "a", "b"}) {
		t.Fatalf("capture %v: %v", call, err)
	}
	if _, err := DecodeCatalogCall("syseng_unbound", []byte("{}")); !errors.Is(err, ErrUnknownTool) {
		t.Fatalf("unknown tool: %v", err)
	}
}

func TestCatalogObservationRejectsAmbiguousCalls(t *testing.T) {
	for _, tc := range []struct{ name, args string }{
		{"syseng_select_tests", `{"repository":{"snapshotKey":"r"},"changedPaths":[null]}`},
		{"syseng_select_tests", `{"repository":{"snapshotKey":"r"},"changedPaths":["\uD800"]}`},
		{"syseng_select_tests", `{"repository":{"snapshotKey":"r"},"changedPaths":[],"changedPaths":["x"]}`},
		{"syseng_plan_continue", `{"requestId":"q","corrections":[{"replacementSelection":"s"}]}`},
		{"syseng_plan_start", `{"modelRevision":"m","scenarioSelections":[]}`},
		{"syseng_examine_codebase", `{"repository":{"snapshotKey":"r","user":"spoof"}}`},
		{"syseng_design", `{"simulation":{}}`},
		{"syseng_generate_source", `{"model":{"modelEntry":"m","snapshotKey":" "},"targetLanguage":"Go"}`},
	} {
		if call, err := DecodeCatalogCall(tc.name, []byte(tc.args)); call != nil || err == nil || errors.Is(err, ErrUnknownTool) {
			t.Errorf("invalid %s decoded as %v, %v", tc.name, call, err)
		}
	}
}
