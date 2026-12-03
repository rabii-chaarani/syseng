// Code generated from a modeled verification fixture. DO NOT EDIT.
package verification_test

import (
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution/contracts"
)

func TestVCUC1003(t *testing.T) {
	for _, scenario := range []struct {
		input        uc10Scenario
		cause        string
		observations []string
	}{
		{uc10Scenario{name: "missingLink", suffix: 0, missing: "missing link", matches: 1},
			"missing link", []string{"resolve 0"}},
		{uc10Scenario{name: "missingCase", suffix: 1, missing: "missing case", matches: 1},
			"missing case", []string{"resolve 1"}},
		{uc10Scenario{name: "missingCheck", suffix: 2, missing: "missing check", matches: 1},
			"missing check", []string{"resolve 2"}},
		{uc10Scenario{name: "missingBuild", suffix: 3, missing: "missing build", matches: 1},
			"missing build", []string{"resolve 3"}},
		{uc10Scenario{name: "unavailableAtLaunch", suffix: 4, launch: "build unavailable at start", matches: 1},
			"build unavailable at start", []string{"resolve 4", "launch 4"}},
		{uc10Scenario{name: "insufficient", suffix: 8, verdict: "inconclusive", matches: 1},
			"insufficient normal evidence 8", []string{"resolve 8", "launch 8", "behaviour 8", "output 8"}},
		{uc10Scenario{name: "earlyInsufficient", suffix: 9, termination: "early", verdict: "inconclusive", matches: 1},
			"insufficient early evidence 9", []string{"resolve 9", "launch 9", "behaviour 9", "output 9"}},
		{uc10Scenario{name: "missingAttribution", suffix: 10, attribution: "absent", matches: 1},
			"tested build unavailable", []string{"resolve 10", "launch 10", "behaviour 10", "output 10"}},
		{uc10Scenario{name: "differentBuild", suffix: 11, attribution: "other", matches: 1},
			"tested build differs from selected build", []string{"resolve 11", "launch 11", "behaviour 11", "output 11"}},
		{uc10Scenario{name: "unresolvedSelection", suffix: 12},
			"selection does not resolve uniquely", []string{}},
		{uc10Scenario{name: "ambiguousSelection", suffix: 13, matches: 2},
			"selection does not resolve uniquely", []string{"resolve 13", "resolve 13"}},
	} {
		t.Run(scenario.input.name, func(t *testing.T) {
			t.Parallel()
			uc10CheckReply(t, scenario.input, contracts.VerificationReply{
				Verdict:      contracts.VerificationVerdictInconclusive,
				Observations: scenario.observations, Cause: uc10Optional(scenario.cause),
			})
		})
	}
}
