package main

import (
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

// Ordinary plans remain unchanged when neither approved native full verifier is present.
// Once one is present, SelectCases checks the complete pinned case set in the scaffold.
// Synthetic receipts are inserted after Red ownership validation and receive no Red/Green pair.
// The platform row's empty case list is intentional; receipt cases come from the pinned scaffold.
// Existing receipt IDs are rejected to prevent silent overwrite of architecture input.
// Each platform receives its own receipt, while unrelated platform rows are skipped.
// SelectCases rejects missing, duplicate, and misowned approved UC02 cases.
// Ownership validation runs first so a synthetic receipt cannot conceal an unowned case.
// New receipts inherit the platform's prerequisites before becoming the full-verifier gate.
// addNativeReceipts requires every pinned UC02 case before adding platform tasks.
func addNativeReceipts(tasks, original map[string]*taskRecord, scaffold scaffoldInput) error {
	if !hasNativeVerifier(original) {
		return nil
	}
	selected, err := nativequalification.SelectCases(scaffold.records)
	if err != nil {
		return err
	}
	for _, target := range nativequalification.Targets {
		base, exists := original[target.Full]
		if !exists {
			continue
		}
		if _, exists := tasks[target.Receipt]; exists {
			return fmt.Errorf("native receipt task already exists: %s", target.Receipt)
		}
		receipt, err := newReceiptTask(target, base, original["Planning.UC02"], tasks[target.Full], selected)
		if err != nil {
			return fmt.Errorf("platform task %s: %w", target.Full, err)
		}
		if err := gateFullTask(tasks[target.Full], target.Receipt); err != nil {
			return err
		}
		tasks[target.Receipt] = receipt
	}
	return nil
}

// hasNativeVerifier keeps ordinary plans outside the platform receipt gate.
// This preserves earlier generator output for plans without a native full verifier.
// This guard preserves the old generator behavior for plans without native full verification.
func hasNativeVerifier(tasks map[string]*taskRecord) bool {
	for _, target := range nativequalification.Targets {
		if _, exists := tasks[target.Full]; exists {
			return true
		}
	}
	return false
}
