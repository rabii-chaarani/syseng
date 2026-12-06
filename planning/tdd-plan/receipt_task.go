package main

import (
	"encoding/json"
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

// Full platform rows intentionally carry no case IDs; SelectCases pins receipts from scaffold.
// Reuse the full task's existing prerequisites so receipts cannot outrun native build inputs.
// The receipt is a verification task only; task projection must not make Red or Green variants.
// FullOutcome appends an idempotent gate so a repeat projection cannot duplicate prose.
// Receipt records reuse the selected scaffold objects, including future tool-specific fields.
// The receipt key comes from the qualification target, not its display label.
// newReceiptTask binds selected pinned cases to their platform and UC02 trace refs.
// The full task itself retains its original case list and all other acceptance fields.
// Only its prerequisite list and outcome gate are amended after the receipt is built.
func newReceiptTask(target nativequalification.Target, platform, owner, full *taskRecord, cases []json.RawMessage) (*taskRecord, error) {
	group, err := taskText(platform, "group")
	if err != nil {
		return nil, err
	}
	model, err := nativeModelTrace(platform, owner)
	if err != nil {
		return nil, err
	}
	prerequisites, err := taskStrings(full, "prerequisites")
	if err != nil {
		return nil, err
	}
	receipt, err := newTask(map[string]any{
		"group": group, "phase": "verification", "label": target.Name + " native qualification receipt",
		"outcome": nativequalification.ReceiptOutcome, "model": model,
		"prerequisites": prerequisites, "verificationCases": nativequalification.CaseIDs,
		"verificationTests": cases,
	})
	if err != nil {
		return nil, fmt.Errorf("create receipt task: %w", err)
	}
	return receipt, nil
}
