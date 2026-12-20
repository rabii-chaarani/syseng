package main

import (
	"database/sql"

	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
)

// Use the exact task projection shared with the Go planner.
type planInputTask = discovery.Task

func (p *graphPlan) derive(tx *sql.Tx, base []planInputTask, s snapshot) error {
	if err := p.detach(tx); err != nil {
		return err
	}
	p.outsideDelivery()
	for i := range base {
		if err := p.owned(tx, &base[i]); err != nil {
			return err
		}
	}
	obligations, err := discovery.FromOwnedCases(base, []byte(s.Approved["inventory"]))
	if err != nil {
		return err
	}
	for _, o := range obligations {
		if err := p.contextualize(o); err != nil {
			return err
		}
	}
	return nil
}
