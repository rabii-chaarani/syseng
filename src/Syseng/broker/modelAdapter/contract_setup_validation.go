package modeladapter

import (
	"context"
	"encoding/json"
	"errors"
)

type contractSetupValidationReport struct {
	Status      string                              `json:"status"`
	Diagnostics []contractSetupValidationDiagnostic `json:"diagnostics"`
}

type contractSetupValidationDiagnostic struct {
	Severity string `json:"severity"`
	Message  string `json:"message"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Pass     string `json:"pass"`
	Code     string `json:"code"`
}

func validateContractSetupModel(ctx context.Context, root, sysml string, sources []string) (contractSetupValidationReport, error) {
	args := append([]string{"-no-record-cache", "-validate", "-format", "json"}, sources...)
	output, stderr, commandErr := runModelValidation(ctx, root, root, sysml, args...)
	if workerReportUnavailable(output, commandErr) {
		return contractSetupValidationReport{}, errors.New(commandFailure("OpenSysML model resolution", stderr, commandErr))
	}
	var report contractSetupValidationReport
	if err := json.Unmarshal(output, &report); err != nil {
		return contractSetupValidationReport{}, errors.New(commandFailure("OpenSysML model resolution report", stderr, err))
	}
	if (commandErr != nil || report.Status != "holds") && !hasValidationErrors(report) {
		return contractSetupValidationReport{}, errors.New(commandFailure("OpenSysML model resolution", stderr, commandErr))
	}
	return report, nil
}

func hasValidationErrors(report contractSetupValidationReport) bool {
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.Severity == "error" {
			return true
		}
	}
	return false
}
