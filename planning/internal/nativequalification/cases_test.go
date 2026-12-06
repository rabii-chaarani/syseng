package nativequalification

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// TestSelectCasesPreservesCompleteRecords proves selection is by unique UC02
// identity and does not discard descriptor fields used by downstream tooling.
func TestSelectCasesPreservesCompleteRecords(t *testing.T) {
	input := []json.RawMessage{
		json.RawMessage(`{"id":"VC-UC02-99","useCase":"UC02","extra":true}`),
		json.RawMessage(`{"id":"VC-UC02-14","useCase":"UC02","path":"retry.go","verifies":["R-UC02-10"]}`),
		json.RawMessage(`{"id":"VC-UC02-10","useCase":"UC02","path":"save.go","custom":{"keep":1}}`),
		json.RawMessage(`{"id":"VC-UC02-11","useCase":"UC02","path":"return.go"}`),
	}
	selected, err := SelectCases(input)
	if err != nil {
		t.Fatal(err)
	}
	// Selection excludes unrelated records but retains the source ordering.
	if !reflect.DeepEqual(selected, input[1:]) {
		t.Fatalf("selection changed descriptor contents or order: %s", selected)
	}
	// The nested custom field proves filtering does not project into a smaller schema.
	// Duplicate records cannot silently satisfy a required case more than once.
	duplicate := append(append([]json.RawMessage{}, input[1:]...), input[1])
	if _, err := SelectCases(duplicate); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate required case should fail, got %v", err)
	}
	// Identity must be unique even when duplicate descriptors differ in content.
	// A required ID attached to a different use case is not a UC02 pass.
	wrongUseCase := append([]json.RawMessage{}, input[1:]...)
	wrongUseCase[0] = json.RawMessage(`{"id":"VC-UC02-14","useCase":"UC10"}`)
	if _, err := SelectCases(wrongUseCase); err == nil || !strings.Contains(err.Error(), "UC02") {
		t.Fatalf("wrong use case should fail, got %v", err)
	}
	// Missing cases are rejected even when the remaining records are valid.
	// This prevents an incomplete pinned source from becoming a partial receipt.
	if _, err := SelectCases(input[1:3]); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("missing required case should fail, got %v", err)
	}
}
