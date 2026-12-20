package main

import (
	"database/sql"
	"slices"
)

func auditAcceptance(tx *sql.Tx, s snapshot, p *planReport) error {
	tasks, err := summaries(tx)
	if err != nil {
		return err
	}
	p.AcceptanceHolds = map[string]string{}
	p.HistoricalFindings = map[string]string{}
	for _, t := range tasks {
		if t.Phase == nil || *t.Phase == "verification" {
			continue
		}
		id := t.ID
		b, err := acceptanceFor(tx, s, id)
		if err != nil {
			return err
		}
		p.Assessed++
		if b.Gap == "" {
			continue
		}
		p.acceptanceFinding(t, b.Gap)
	}
	return nil
}
func (p *planReport) acceptanceFinding(t taskSummary, gap string) {
	reason := t.WorkItem + ": " + gap
	if t.State == "completed" {
		p.HistoricalFindings[t.ID] = reason
		return
	}
	p.AcceptanceHolds[t.ID] = reason
	if t.State == "claimed" && !slices.Contains(p.Suspended, t.ID) {
		p.Suspended = append(p.Suspended, t.ID)
	}
}
