package modeladapter

import (
	"encoding/json"
	"errors"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"testing"
)

func TestWarningCannotMaskFailedValidation(t *testing.T) {
	for _, tc := range []struct {
		status  string
		err     error
		blocked bool
	}{
		{"holds", nil, false}, {"unresolved", nil, true}, {"holds", errors.New("interrupted"), true},
	} {
		var report validationReport
		if err := json.Unmarshal([]byte(`{"diagnostics":[{"severity":"warning","message":"check"}]}`), &report); err != nil {
			t.Fatal(err)
		}
		report.Status = tc.status
		var result bc.ModelEvidenceResult
		applyValidationReport(&result, report, "", "", nil, tc.err)
		if (result.Blocker != nil) != tc.blocked || result.Diagnostics == nil || len(result.Diagnostics.Entries) != 1 {
			t.Errorf("%v: %+v", tc, result)
		}
	}
}
