package main

import (
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
)

func (p *graphPlan) behaviour(o discovery.Obligation) error {
	parent, ok := p.tasks[o.Parent]
	if !ok {
		return fmt.Errorf("unknown behaviour parent %q", o.Parent)
	}
	if o.Unresolved != "" {
		p.resolve(o.Parent, o.ID, o.Unresolved)
		return nil
	}
	if o.ID == "" || o.Owner == "" || o.Outcome == "" {
		return fmt.Errorf("incomplete behaviour for %s", o.Parent)
	}
	if err := p.createPair(o); err != nil {
		return err
	}
	for _, dep := range o.Prerequisites {
		p.depend(o.ID+".red", dep, "required for "+o.Outcome)
	}
	p.depend(o.ID, o.ID+".red", "expected failure")
	p.depend(parent.ID, o.ID, "behaviour acceptance")
	return nil
}
