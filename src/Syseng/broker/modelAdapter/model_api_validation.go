package modeladapter

import (
	"context"
	"encoding/json"
	"errors"
)

type modelLoadError struct{ file, message string }

func (e modelLoadError) Error() string { return e.message }

type validationReport struct {
	Status      string `json:"status"`
	Diagnostics []struct {
		Severity string `json:"severity"`
		Pass     string `json:"pass"`
		Code     string `json:"code"`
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
		if ctx.Err() == nil && report.Status == "unresolved" {
			for _, d := range report.Diagnostics {
				if d.Severity == "error" && d.File != "" && d.Message != "" {
					return modelLoadError{d.File, d.Message}
				}
			}
		}
		return errors.New(commandFailure("OpenSysML model resolution", stderr, commandErr))
	}
	return nil
}
