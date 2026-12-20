package acceptance

import (
	"strings"
	"testing"
)

func TestNativeScopeCatalog(t *testing.T) {
	refs := []string{"MacOSManagedFirstNeeds"}
	for i, n := range native {
		b := Resolve(n.Model, n.Task, refs, nil)
		if i >= 3 {
			if b.ID != "" || !strings.Contains(b.Gap, n.Task[len(n.Task)-2:]+"-02") || !strings.Contains(b.Gap, "-03") {
				t.Fatal(n.Task, b.Gap)
			}
			continue
		}
		if len(b.Criteria) != []int{5, 3, 5}[i] || b.ID == "" {
			t.Fatal(n.Task, b.Gap)
		}
		for _, c := range b.Criteria {
			if len(c.Sources) == 0 || c.Disposition == "" || c.Expected == "" {
				t.Fatal(c.Source)
			}
		}
		if Resolve(approved.Model, n.Task, refs, nil).Gap == "" || Resolve(n.Model, n.Task, nil, nil).Gap == "" || Resolve(n.Model, n.Task+".other", refs, nil).Gap == "" {
			t.Fatal("scope leaked", n.Task)
		}
	}
}
