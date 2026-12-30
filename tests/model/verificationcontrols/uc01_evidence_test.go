package verificationcontrols

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"text/template"

	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
)

type validation struct {
	Name, Finding, Elements, Failed, Fixed, Approved string
	Marker, Blocked, Repaired, Captured, Issued      int
	BadOffer, GoodOffer                              bool
}

func quotedItems(items []string) string {
	quoted := make([]string, len(items))
	for i, s := range items {
		quoted[i] = strconv.Quote(s)
	}
	return "(" + strings.Join(quoted, ", ") + ")"
}

func listPin(t *testing.T, tr designTrace, key string) []string {
	t.Helper()
	var items []string
	if err := json.Unmarshal([]byte(tr.pins[key]), &items); err != nil {
		t.Fatalf("%s %v", key, err)
	}
	return items
}

func lastStep(t *testing.T, steps []string, name string) int {
	t.Helper()
	for i := len(steps) - 1; i >= 0; i-- {
		if steps[i] == name {
			return i + 1
		}
	}
	t.Fatalf("missing %s", name)
	return 0
}

func checkDesignEvidence(t *testing.T, traces map[string]designTrace) {
	const subject = "UC01Fixture::auditedSystem"
	var policies []struct {
		Name                     string
		Allow                    bool
		Prohibitions, Exceptions []string
	}
	if err := json.Unmarshal([]byte(solver.Read(t, designData+"policies.json")), &policies); err != nil || len(policies) != 7 {
		t.Fatalf("policies: %v", err)
	}
	flags := []string{"-instantiate", subject}
	for _, p := range policies {
		changed := len(listPin(t, traces[p.Name], "workingKeys")) > 0
		flags = append(flags, "-requirement", fmt.Sprintf("SysengModelEditRequirements::enforceAgentEditAuthorisation(hasApplicableAllowRule=%t, matchingProhibitions=%s, exceptedProhibitions=%s, workingModelChanged=%t) %s", p.Allow, quotedItems(p.Prohibitions), quotedItems(p.Exceptions), changed, subject))
	}
	fixed := traces["corrected"]
	var events []validation
	for _, control := range []struct{ name, rule string }{{"cycle", "componentDependencyCycle"}, {"api", "componentMissingRequiredApi"}} {
		failed := traces[control.name]
		n := len(failed.steps)
		elements := listPin(t, failed, "affectedElements")
		rules := listPin(t, failed, "findingRules")
		if len(rules) == 0 {
			t.Fatal("missing finding")
		}
		v := validation{Name: control.name, Finding: strconv.Quote(rules[0]), Elements: quotedItems(elements),
			Failed: failed.pins["workingFingerprint"], Fixed: fixed.pins["workingFingerprint"], Approved: fixed.pins["approvedFingerprint"],
			Marker: lastStep(t, failed.steps, "runApplicableChecks"), Blocked: n, Repaired: n + lastStep(t, fixed.steps, "runApplicableChecks"),
			Issued: n + lastStep(t, fixed.steps, "issueOffer"), Captured: n + lastStep(t, fixed.steps, "recordStageEvidence"),
			BadOffer: failed.pins["reviewOfferId"] != `""`, GoodOffer: fixed.pins["reviewOfferId"] != `""`}
		events = append(events, v)
		var values []string
		for _, part := range []string{"failure", "pass", "blocked", "ready", "issued"} {
			id := "UC01Fixture::" + control.name + part
			flags = append(flags, "-instantiate", id)
			values = append(values, id)
		}
		complete := failed.pins["recipients"] == "2" && len(elements) > 0
		flags = append(flags, "-analysis", fmt.Sprintf(`SysengUC01Verification::VerifyValidationBeforeApproval(captureComplete=%t, failingDraftFingerprint=%s, correctedDraftFingerprint=%s, expectedRule=%q, expectedElements=("ComponentA","ComponentB"), validationEvents=(%s, %s), approvalStates=(%s, %s), approvalRequests=(%s)) %s`, complete, v.Failed, v.Fixed, control.rule, values[0], values[1], values[2], values[3], values[4], subject))
	}
	tmpl, err := template.New("validation").Parse(solver.Read(t, designData+"validation.sysml.tmpl"))
	if err != nil {
		t.Fatal(err)
	}
	var source strings.Builder
	if err := tmpl.Execute(&source, events); err != nil {
		t.Fatal(err)
	}
	vc05, r11 := 0, 0
	for _, c := range checked(t, source.String(), flags, designFixtures, 9) {
		if slices.ContainsFunc(c.Lines, func(l string) bool { return strings.Contains(l, " verdict: pass") }) {
			vc05++
		}
		if slices.ContainsFunc(c.Lines, func(l string) bool { return strings.Contains(l, "Requirement ") && strings.Contains(l, "satisfied") }) {
			r11++
		}
	}
	if vc05 != 2 || r11 != 7 {
		t.Fatalf("unexpected VC05 and R11 verdict counts %d %d", vc05, r11)
	}
}
