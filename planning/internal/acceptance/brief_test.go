package acceptance

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func TestApprovedExchanges(t *testing.T) {
	for source, ends := range approved.Connections {
		parts := strings.Split(source, "::")
		scope := parts[1] + ".wire." + parts[2]
		model := append([]string{source}, ends...)
		b := Resolve(approved.Model, scope, model, nil)
		if b.Gap != "" || b.ID != fmt.Sprintf("%x", sha256.Sum256([]byte(b.Artifact))) || b.Behavior == "" || len(b.Criteria) != 1 {
			t.Errorf("%s: %+v", source, b)
		}
		if Resolve(approved.Model, scope, model[:2], nil).Gap == "" {
			t.Fatal("accepted an unspecified endpoint")
		}
		if Resolve("old", scope, model, nil).Gap == "" {
			t.Fatal("accepted a stale contract")
		}
	}
}
func TestApprovedCases(t *testing.T) {
	for id := range approved.Cases {
		b := Resolve(approved.Model, "Behavior."+id, nil, []string{id})
		if b.Gap != "" || b.Criteria[0].Source == "" {
			t.Errorf("missing approved case %s", id)
		}
	}
	for _, ids := range [][]string{nil, {"VC-UC09-01"}, {"VC-UC09-01", "VC-UC09-01"}, {"VC-UC09-01", "VC-UC12-01"}} {
		if Resolve(approved.Model, "CodeEvidence.UC09", nil, ids).Gap == "" {
			t.Fatal("accepted incomplete or conflicting scope", ids)
		}
	}
}
