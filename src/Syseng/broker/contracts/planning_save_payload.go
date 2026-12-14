package contracts

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/src/Syseng/internal/contractbase"
)

// PlanningSavePayloadIdentity identifies the exact completed request and ordered
// plan on the UC02 store boundary.
func PlanningSavePayloadIdentity(caller contractbase.AuthenticatedCaller, pin *string, record RequestEvidence) (string, error) {
	if record.Plan == nil || len(record.Plan.Tasks) == 0 {
		return "", errors.New("planning save requires a nonempty candidate")
	}

	rules := make([]any, 0, len(record.RulesUsed))
	for _, rule := range record.RulesUsed {
		links := make([]any, 0, len(rule.PrerequisiteLinks))
		for _, link := range rule.PrerequisiteLinks {
			links = append(links, []any{link.Dependent, link.Prerequisite})
		}
		rules = append(rules, []any{rule.Content, links})
	}
	tasks := make([]any, 0, len(record.Plan.Tasks))
	for _, task := range record.Plan.Tasks {
		tasks = append(tasks, []any{
			task.SourceElement, planningStrings(task.Prerequisites), task.ObservableOutcome,
			planningStrings(task.Actions), planningStrings(task.Components), planningStrings(task.Interfaces),
			planningStrings(task.VerificationCases), planningStrings(task.GapNotes),
		})
	}

	payload := []any{
		"syseng-plan-save-v1",
		[]string{caller.ProjectId, caller.PrincipalId, string(caller.Role)},
		record.RequestId, pin,
		[]any{record.RequestId, record.CallerId, record.ModelRevision, planningStrings(record.ScenarioSelections),
			planningStrings(record.UnresolvedSelections), record.Closed, rules, tasks},
	}
	if !validPlanningPayloadUTF8(payload) {
		return "", errors.New("planning save contains invalid UTF-8")
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	identity := sha256.Sum256(encoded)
	return hex.EncodeToString(identity[:]), nil
}

func planningStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func validPlanningPayloadUTF8(value any) bool {
	switch value := value.(type) {
	case string:
		return utf8.ValidString(value)
	case *string:
		return value == nil || utf8.ValidString(*value)
	case []string:
		for _, element := range value {
			if !utf8.ValidString(element) {
				return false
			}
		}
	case []any:
		for _, element := range value {
			if !validPlanningPayloadUTF8(element) {
				return false
			}
		}
	}
	return true
}
