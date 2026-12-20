// A generated plan can become a review input. Create the file exclusively
// so a rerun cannot overwrite a plan that an implementer already cited.
// Keep the JSON readable and report a final close error as a write failure;
// the CLI prints the new output path only after this call succeeds.
// Return the error for the caller's output path instead of selecting another name.
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func writeNewPlan(path string, plan generatedPlan) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0666)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	encodeErr, closeErr := encoder.Encode(plan), file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return fmt.Errorf("close plan output: %w", closeErr)
	}
	return nil
}
