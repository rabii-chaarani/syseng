package modeladapter

import (
	"fmt"
	"path/filepath"
	"strings"
)

func contractSetupDiagnosticGap(root string, diagnostic contractSetupValidationDiagnostic) string {
	location := diagnostic.File
	if filepath.IsAbs(location) {
		if relative, ok := relativeTo(root, location); ok {
			location = filepath.ToSlash(relative)
		}
	}
	if location != "" && diagnostic.Line > 0 {
		location = fmt.Sprintf("%s:%d:%d", location, diagnostic.Line, diagnostic.Column)
	}
	cause := strings.TrimSpace(diagnostic.Message)
	if cause == "" {
		cause = "OpenSysML reported an invalid selected model"
	}
	return formatContractSetupDiagnostic(location, diagnostic, cause)
}

func formatContractSetupDiagnostic(location string, diagnostic contractSetupValidationDiagnostic, cause string) string {
	prefix := "OpenSysML model is invalid"
	if diagnostic.Code == "syntax" || diagnostic.Pass == "syntax" {
		prefix = "OpenSysML model syntax is invalid"
	}
	if location != "" {
		return fmt.Sprintf("%s at %s: %s", prefix, location, cause)
	}
	return prefix + ": " + cause
}
