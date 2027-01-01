package verificationcontrols

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestProjectDecisionLifecycle(t *testing.T) {
	cases := []struct {
		name, route, origin, result              string
		policyChanged, basisChanged, needsReview bool
		path                                     string
	}{
		{"failedCheck", "blocked", "automatic", "pending", false, false, false, "checking blocked"},
		{"pendingOffer", "humanReview", "humanReview", "pending", false, false, true, "checking awaitingReview"},
		{"awaitAuto", "automatic", "automatic", "pending", false, false, false, "checking automatic"},
		{"changedOffer", "humanReview", "humanReview", "pending", true, false, false, "checking retired"},
		{"staleAttempt", "automatic", "automatic", "pending", false, true, false, "checking retired"},
		{"policyFirst", "automatic", "automatic", "pending", true, false, true, "checking retired"},
		{"conflict", "automatic", "automatic", "pending", false, false, true, "checking retired"},
		{"falseDecline", "automatic", "automatic", "declined", false, false, false, "checking blocked"},
		{"lostReply", "automatic", "automatic", "unknown", true, false, true, "checking reconciling"},
		{"withheld", "humanReview", "humanReview", "declined", false, false, true, "checking withheld"},
		{"human", "humanReview", "humanReview", "committed", false, false, true, "checking recorded retained"},
		{"automated", "automatic", "automatic", "committed", false, false, false, "checking recorded retained"},
		{"wrongOrigin", "humanReview", "automatic", "committed", false, false, true, "checking blocked"},
		{"tightened", "automatic", "automatic", "committed", true, false, true, "checking recorded reopened"},
		{"unrelated", "automatic", "automatic", "committed", true, false, false, "checking recorded retained"},
		{"relaxed", "humanReview", "humanReview", "committed", true, false, false, "checking recorded retained"},
		{"revised", "humanReview", "humanReview", "committed", false, true, true, "checking recorded reopened"},
	}
	var source strings.Builder
	source.WriteString("package ProjectCases { private import SysengUC01ProjectDecision::*; private import SysengUC01ProjectObservation::*; private import SysengUC01ProjectReview::*;")
	flags := []string{"-trace", "-schedule", "declared"}
	for _, c := range cases {
		fmt.Fprintf(&source, `state def Case_%s :> DecisionLifecycle {
   attribute :>> route = DecisionRoute::%s;
   attribute :>> origin = DecisionRoute::%s;
   attribute :>> result = Settlement::%s;
   attribute :>> policyChanged = %t;
   attribute :>> basisChanged = %t;
   attribute :>> needsReview = %t;
  }`, c.name, c.route, c.origin, c.result, c.policyChanged, c.basisChanged, c.needsReview)
		flags = append(flags, "-state", "ProjectCases::Case_"+c.name)
	}
	checks := checked(t, source.String()+"}", append(flags, "-advance", "2"), nil, len(cases))
	// OpenSysML reports the shared clock trace on the first check.
	var want []string
	for _, c := range cases {
		states := strings.Fields(c.path)
		for j := 1; j < len(states); j++ {
			want = append(want, states[j-1]+" -> "+states[j])
		}
	}
	checkDecisionPaths(t, checks, want)
}

func checkDecisionPaths(t *testing.T, checks []check, want []string) {
	t.Helper()
	var got []string
	for _, check := range checks {
		for _, line := range check.Lines {
			if strings.Contains(line, "choice step") {
				t.Fatal("ambiguous decision")
			}
			if m := transition.FindStringSubmatch(line); m != nil {
				got = append(got, m[1])
			}
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("transitions %v want %v", got, want)
	}
}

func TestProjectDecisionLifecycleEvents(t *testing.T) {
	cases := []struct{ name, route, notices, path string }{
		{"policyFirst", "humanReview", "superseded saved", "awaitingReview retired"},
		{"automaticFirst", "automatic", "saved reviewAdded", "automatic recorded retained reopened"},
		{"cancelAuto", "automatic", "superseded saved", "automatic retired"},
		{"preserveReceipt", "humanReview", "saved reviewAdded", "awaitingReview recorded retained"},
		{"reopenBasis", "humanReview", "saved evidenceChanged", "awaitingReview recorded retained reopened"},
		{"recover", "automatic", "unknown foreign saved found reviewAdded", "automatic reconciling recorded retained reopened"},
		{"foreignOnly", "automatic", "unknown foreign saved", "automatic reconciling"},
		{"noWrite", "humanReview", "unknown absent saved", "awaitingReview reconciling retired"},
		{"reject", "humanReview", "refused saved", "awaitingReview withheld"},
	}
	var s strings.Builder
	s.WriteString(`package DecisionEventsFixture {
 private import SysengUC01ProjectDecision::*;
 private import SysengUC01DecisionEvents::*;
 private import SysengUC01ProjectObservation::*;
 private import SysengUC01ProjectReview::*;
 `)
	flags := []string{"-trace", "-schedule", "declared"}
	var drive strings.Builder
	var want []string
	tick := 1
	for _, c := range cases {
		fmt.Fprintf(&s, `part %s { exhibit state life : DecisionLifecycle {
  attribute :>> route = DecisionRoute::%s;
  attribute :>> origin = DecisionRoute::%s;
  attribute :>> result = Settlement::pending;
  attribute :>> policyChanged = false;
  attribute :>> basisChanged = false;
  attribute :>> needsReview = %t;
  attribute :>> attemptKey = "%s";
 } }
 `, c.name, c.route, c.route, c.route == "humanReview", c.name)
		flags = append(flags, "-instantiate", "DecisionEventsFixture::"+c.name)
		path := strings.Fields(c.path)
		for i := 1; i < len(path); i++ {
			want = append(want, path[i-1]+" -> "+path[i])
		}
		for i, n := range strings.Fields(c.notices) {
			key := c.name
			if n == "foreign" {
				key = "stale"
				n = "found"
			}
			fmt.Fprintf(&s, `item %s%d : DecisionNotice = new DecisionNotice(attemptKey = "%s", origin = DecisionRoute::%s, kind = NoticeKind::%s);
`, c.name, i, key, c.route, n)
			fmt.Fprintf(&drive, "then send %s%d to %s; then accept after 1 [SI::s];\n", c.name, i, c.name)
			tick++
		}
	}
	fmt.Fprintf(&s, "action drive { first start; then accept after 1 [SI::s]; %s then done; } }", drive.String())
	checks := checked(t, s.String(), append(flags, "-action", "DecisionEventsFixture::drive", "-advance", fmt.Sprint(tick+1)), nil, 1)
	checkDecisionPaths(t, checks, want)
}
