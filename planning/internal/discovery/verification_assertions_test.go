package discovery

import (
	"reflect"
	"strings"
	"testing"
)

func assertModelCase(t *testing.T, first Obligation) {
	t.Helper()
	if first.Parent != "Planning.UC02" || first.Owner != "Syseng.broker.planning" ||
		!reflect.DeepEqual(first.Cases, []string{"VC-UC02-01"}) || first.Unresolved != "" {
		t.Fatalf("case obligation = %#v", first)
	}
	for _, ref := range []string{"ModelCaseOne", "CaseOneProcedure", "R-UC02-01"} {
		if !strings.Contains(first.Outcome, ref) {
			t.Fatalf("case outcome %q omits %q", first.Outcome, ref)
		}
	}
}

func assertCaseAggregate(t *testing.T, aggregate Obligation) {
	t.Helper()
	wantCases := []string{"VC-UC02-01", "VC-UC02-02"}
	wantPrerequisites := []string{"Behavior.VC-UC02-01.green", "Behavior.VC-UC02-02.green"}
	if !reflect.DeepEqual(aggregate.Cases, wantCases) || !reflect.DeepEqual(aggregate.Prerequisites, wantPrerequisites) {
		t.Fatalf("aggregate = %#v", aggregate)
	}
}
