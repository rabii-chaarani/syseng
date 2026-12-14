package main

import (
	"database/sql"
	"slices"
	"strings"
)

func (p *graphPlan) owned(tx *sql.Tx, t *planInputTask) error {
	t.Prerequisites = slices.Clone(p.dependencies[t.ID])
	if t.Phase != "green" {
		return nil
	}
	// The aggregate may cite neighbouring cases for compatibility. Only
	// cases owned by its paired use-case Red describe independent behaviours.
	t.Cases = nil
	for _, dep := range p.dependencies[t.ID] {
		red, err := readTask(tx, dep)
		if err != nil {
			return err
		}
		if red.ImplementationTask == nil || *red.ImplementationTask != t.ID {
			continue
		}
		suffix := t.ID[strings.LastIndex(t.ID, ".")+1:]
		if len(suffix) != 4 || !strings.HasPrefix(suffix, "UC") {
			continue
		}
		for _, vc := range red.VerificationCases {
			if strings.HasPrefix(vc, "VC-"+suffix+"-") {
				t.Cases = append(t.Cases, vc)
			}
		}
		t.Prerequisites = slices.Clone(p.dependencies[dep])
	}
	return nil
}
