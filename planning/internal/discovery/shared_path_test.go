package discovery

import (
	"strings"
	"testing"
)

func TestDiscoverFlagsCasesSharingOneGeneratedTestPath(t *testing.T) {
	manifest := discoveryManifest(t,
		verificationFixture("VC-UC02-01", "ModelCaseOne", "CaseOneProcedure", "tests/UC02/shared_test.go", "R-UC02-01"),
		verificationFixture("VC-UC02-02", "ModelCaseTwo", "CaseTwoProcedure", "tests/UC02/shared_test.go", "R-UC02-02"),
	)
	got, err := Discover([]Task{{
		ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01", "VC-UC02-02"},
	}}, manifest)
	if err != nil {
		t.Fatal(err)
	}
	for _, obligation := range got {
		if obligation.Unresolved == "" {
			t.Errorf("%s should be unresolved because its test path is shared: %#v", obligation.ID, obligation)
			continue
		}
		if strings.HasPrefix(obligation.ID, "Behavior.Aggregate.") {
			if !strings.Contains(obligation.Unresolved, "aggregate contains unresolved case") {
				t.Errorf("aggregate should carry its unresolved child status: %#v", obligation)
			}
		} else if !strings.Contains(obligation.Unresolved, "share one generated test path") {
			t.Errorf("%s should report its shared test path: %#v", obligation.ID, obligation)
		}
	}
}
