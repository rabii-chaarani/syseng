package codeevidence

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func appendUC14IncompleteDrafts(submissions *modelvalue.List[codecontracts.Submission], drafts modelvalue.Nonempty[string], blocker string) {
	for _, contents := range drafts {
		*submissions = append(*submissions, incompleteUC14Submission(contents, blocker, nil))
	}
}

func incompleteUC14Submission(contents, blocker string, findings modelvalue.List[string]) codecontracts.Submission {
	return codecontracts.Submission{
		Contents: contents, Findings: slices.Clone(findings), Blocker: stringPointer(blocker),
	}
}

func uc14DraftFingerprint(draft modelvalue.List[brokercontracts.SourceFile]) (string, error) {
	data, err := json.Marshal(draft)
	if err != nil {
		return "", err
	}
	fingerprint := sha256.Sum256(data)
	return hex.EncodeToString(fingerprint[:]), nil
}

func uc14ModelFindings(diagnostics *brokercontracts.ModelDiagnostics) modelvalue.List[string] {
	if diagnostics == nil {
		return nil
	}
	findings := make(modelvalue.List[string], 0, len(diagnostics.Entries))
	for _, diagnostic := range diagnostics.Entries {
		parts := modelvalue.List[string]{}
		if severity := strings.TrimSpace(diagnostic.Severity); severity != "" {
			parts = append(parts, severity)
		}
		if detail := strings.TrimSpace(diagnostic.Text); detail != "" {
			parts = append(parts, detail)
		}
		finding := strings.Join(parts, ": ")
		if diagnostic.SourceLocation != nil && strings.TrimSpace(*diagnostic.SourceLocation) != "" {
			location := strings.TrimSpace(*diagnostic.SourceLocation)
			if finding == "" {
				finding = location
			} else {
				finding += " at " + location
			}
		}
		if finding == "" {
			finding = "Model validation reported a finding without details."
		}
		findings = append(findings, finding)
	}
	return findings
}

func uc14HasEstablishedViolation(diagnostics *brokercontracts.ModelDiagnostics) bool {
	if diagnostics == nil {
		return false
	}
	for _, diagnostic := range diagnostics.Entries {
		severity := strings.ToLower(strings.TrimSpace(diagnostic.Severity))
		if strings.Contains(severity, "error") || strings.Contains(severity, "fatal") || strings.Contains(severity, "violation") {
			return true
		}
	}
	return false
}
