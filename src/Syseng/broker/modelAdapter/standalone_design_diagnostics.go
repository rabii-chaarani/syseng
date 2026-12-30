package modeladapter

import (
	"path/filepath"
	"strings"
)

func standaloneDesignFindings(root string, paths []string, report validationReport) []string {
	var findings []string
	for _, diagnostic := range report.Diagnostics {
		switch strings.ToLower(strings.TrimSpace(diagnostic.Severity)) {
		case "error", "fatal", "violation":
			finding := contractSetupValidationDiagnostic{
				Severity: diagnostic.Severity,
				Message:  "draft failed OpenSysML validation (code " + sanitizeStandaloneDesignCode(diagnostic.Code) + ")",
				File:     standaloneDesignDiagnosticFile(root, paths, diagnostic.File),
				Line:     diagnostic.Line,
				Column:   diagnostic.Column,
				Pass:     diagnostic.Pass,
				Code:     diagnostic.Code,
			}
			findings = append(findings, contractSetupDiagnosticGap("", finding))
		}
	}
	return findings
}

func standaloneDesignDiagnosticFile(root string, paths []string, file string) string {
	if filepath.IsAbs(file) {
		relative, ok := relativeTo(root, file)
		if !ok {
			return "source"
		}
		file = relative
	}
	path, err := cleanModelPath(filepath.ToSlash(file))
	if err != nil {
		return "source"
	}
	for _, source := range paths {
		if strings.EqualFold(filepath.ToSlash(source), filepath.ToSlash(path)) {
			return source
		}
	}
	return "source"
}

func sanitizeStandaloneDesignCode(value string) string {
	code := strings.Map(func(r rune) rune {
		if strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_.-", r) {
			return r
		}
		return -1
	}, value)
	if len(code) > 80 {
		code = code[:80]
	}
	if code == "" {
		return "unknown"
	}
	return code
}
