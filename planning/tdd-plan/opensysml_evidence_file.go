// Use a distinct file for each native invocation. A rerun creates another
// record with its own exit and streams, so it cannot replace evidence
// already cited by a reviewer. An encoding error removes only the
// incomplete file created by this invocation.
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// writeOpenSysMLEvidence publishes one process record to the evidence directory.
func writeOpenSysMLEvidence(directory string, data map[string]any) error {
	file, err := os.CreateTemp(directory, "generate_tdd_plan-*.json")
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	encoder.SetEscapeHTML(false)
	encodeErr, closeErr := encoder.Encode(data), file.Close()
	if encodeErr != nil {
		_ = os.Remove(file.Name())
		return encodeErr
	}
	if closeErr != nil {
		return fmt.Errorf("close validation evidence: %w", closeErr)
	}
	return nil
}
