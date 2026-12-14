package agentHostProfile

import (
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type observationReport struct {
	AttemptId      string    `json:"attemptId,case:strict"`
	Decision       string    `json:"decision,case:strict"`
	EffectOutcomes []*string `json:"effectOutcomes,case:strict"`
}

func decodeAttemptReport(payload jsonv1.RawMessage, attemptID string) (contracts.AttemptReport, error) {
	var empty contracts.AttemptReport
	if len(payload) == 0 {
		return empty, errors.New("host observation broker returned no report")
	}
	if !jsontext.Value(payload).IsValid() {
		return empty, errors.New("host observation broker returned an invalid report value")
	}
	var report observationReport
	if err := json.Unmarshal(payload, &report, json.RejectUnknownMembers(true), json.MatchCaseInsensitiveNames(false)); err != nil {
		return empty, fmt.Errorf("decode host observation report: %w", err)
	}
	if report.AttemptId == "" || report.AttemptId != attemptID || report.Decision == "" || report.EffectOutcomes == nil {
		return empty, errors.New("host observation report does not match the attempt or required report shape")
	}
	outcomes, err := decodeEffectOutcomes(report.EffectOutcomes)
	if err != nil {
		return empty, err
	}
	return contracts.AttemptReport{AttemptId: report.AttemptId, Decision: report.Decision, EffectOutcomes: outcomes}, nil
}
