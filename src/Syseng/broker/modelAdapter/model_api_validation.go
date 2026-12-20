package modeladapter

import (
	"context"
	"encoding/json"
	"errors"
)

type validationReport struct {
	Status      string `json:"status"`
	Diagnostics []struct {
		Severity string `json:"severity"`
		Message  string `json:"message"`
		File     string `json:"file"`
		Line     int    `json:"line"`
		Column   int    `json:"column"`
	} `json:"diagnostics"`
}

func validateModelAPI(ctx context.Context, root, sysml string, sources []string) error {
	args := append([]string{"-no-record-cache", "-validate", "-format", "json"}, sources...)
	output, stderr, commandErr := runModelValidation(ctx, root, root, sysml, args...)
	if workerReportUnavailable(output, commandErr) {
		return errors.New(commandFailure("OpenSysML model resolution", stderr, commandErr))
	}
	var report validationReport
	if err := json.Unmarshal(output, &report); err != nil {
		return errors.New(commandFailure("OpenSysML model resolution report", stderr, err))
	}
	if commandErr != nil || report.Status != "holds" {
		return errors.New(commandFailure("OpenSysML model resolution", stderr, commandErr))
	}
	return nil
}
