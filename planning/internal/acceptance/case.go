package acceptance

import (
	"slices"
	"strings"
)

func (b *Brief) fromCases(ids, model []string) {
	ids = slices.Sorted(slices.Values(ids))
	var behaviors []string
	for i, id := range ids {
		c, ok := approved.Cases[id]
		if !ok || (i > 0 && ids[i-1] == id) || (c.Owner != b.Scope && b.Scope != "Behavior."+id) {
			b.Gap = "missing or conflicting approved scope for " + id
			return
		}
		if c.Source == "" || len(c.Requirements) == 0 || c.Behavior == "" || c.Condition == "" || c.Expected == "" {
			b.Gap = "incomplete approved requirement or objective for " + id
			return
		}
		c.Case = id
		b.Criteria = append(b.Criteria, c.Criterion)
		if !slices.Contains(behaviors, c.Behavior) {
			behaviors = append(behaviors, c.Behavior)
		}
	}
	for id, c := range approved.Cases {
		if c.Owner == b.Scope && !slices.Contains(ids, id) {
			b.Gap = "incomplete verification case set for " + b.Scope
			return
		}
	}
	b.Behavior = strings.Join(behaviors, "\n")
	b.includeWorkflow(model)
}
