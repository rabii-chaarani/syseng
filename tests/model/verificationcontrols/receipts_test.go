package verificationcontrols

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"
)

const uc02 = "verification/UC02/Stage5_UC02_"

func checked(t *testing.T, source string, flags, extra []string, count int) []check {
	t.Helper()
	r, code := execute(t, source, flags, extra)
	return requireChecks(t, r, code, count)
}
func requireChecks(t *testing.T, r report, code, count int) []check {
	t.Helper()
	if code != 0 || r.Exit == nil || *r.Exit != 0 || len(r.Diagnostics)+len(r.Errors) != 0 || len(r.Checks) != count {
		t.Fatalf("sysml exit %d, checks %d of %d, diagnostics %s errors %s", code, len(r.Checks), count, r.Diagnostics, r.Errors)
	}
	for _, c := range r.Checks {
		if c.Status != "holds" {
			t.Fatalf("%s: %s", c.Subject, c.Status)
		}
	}
	return r.Checks
}

func TestUC02Receipts(t *testing.T) {
	for _, suite := range []struct {
		name  string
		count int
		enum  bool
	}{
		{"CheckReceipt", 24, true}, {"CheckOwnerReceipt", 16, true}, {"CheckAdmission", 10, false},
		{"CheckContinuation", 2, false}, {"CheckInputRead", 13, false}, {"CheckStoreFence", 8, false},
		{"CheckReconciliation", 19, false}, {"CheckRestoration", 11, false}, {"CheckDurableApplication", 16, false},
		{"CheckColdReadmission", 5, false}, {"CheckSettlement", 22, true},
	} {
		t.Run(suite.name, func(t *testing.T) {
			scope, subject, fixture := "UC02Stage7SaveReceiptFixtures::", "product", "UC02_Stage7_save_receipt_fixtures.sysml"
			if suite.name == "CheckSettlement" {
				scope, subject, fixture = "UC02SettlementControl::", "system", uc02+"trusted_settlement.sysml"
			}
			flags := []string{"-instantiate", scope + subject}
			var expected []string
			for row := range strings.Lines(read(t, "testdata/"+suite.name+".tsv")) {
				want, args, ok := strings.Cut(strings.TrimSuffix(row, "\n"), "\t")
				if !ok {
					t.Fatalf("invalid control %q", row)
				}
				expected = append(expected, want)
				flags = append(flags, "-analysis", scope+suite.name+"("+strings.ReplaceAll(args, "@", scope)+") "+scope+subject)
			}
			if len(expected) != suite.count {
				t.Fatalf("expected %d controls, got %d", suite.count, len(expected))
			}
			for i, result := range checked(t, read(t, "../"+fixture), flags, nil, suite.count) {
				if len(result.Values) != 1 {
					t.Fatalf("%s: expected one value, got %v", result.Subject, result.Values)
				}
				got := result.Values[0].Value
				if i := strings.LastIndex(got, "::"); suite.enum && i >= 0 {
					got = got[i+2:]
				}
				if got != expected[i] {
					t.Errorf("row %d %s: got %q want %q", i+1, result.Subject, got, expected[i])
				}
			}
		})
	}
}

func TestUC05SourceEvidence(t *testing.T) {
	var want map[string]bool
	if err := json.Unmarshal([]byte(read(t, "testdata/UC05.json")), &want); err != nil {
		t.Fatal(err)
	}
	c := checked(t, read(t, "testdata/UC05.sysml"), []string{"-action", "UC05AuthorityTrace::check"}, nil, 1)[0]
	got := map[string]bool{}
	for _, p := range c.Values {
		if _, ok := want[p.Name]; !ok {
			continue
		}
		if p.Value != "true" && p.Value != "false" {
			t.Fatalf("%s invalid boolean %q", p.Name, p.Value)
		}
		got[p.Name] = p.Value == "true"
	}
	if len(want) != 16 || !maps.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
