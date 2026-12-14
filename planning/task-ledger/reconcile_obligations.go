package main

import (
	"fmt"
	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
)

func (p *graphPlan) resolve(parent, issue, criterion string, needs ...string) string {
	identity := hashValue([]any{parent, issue, criterion, needs})
	id := "Resolve." + parent + "." + identity[:16]
	p.nodes[id] = node{id, parent, "resolution", p.tasks[parent].WorkItem, criterion, identity, []string{}}
	for _, need := range needs {
		p.depend(id, need, "evidence required to resolve "+issue)
	}
	p.depend(parent, id, issue)
	p.report.Reasons[id] = criterion
	return id
}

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
	if len(o.Cases) == 0 {
		o.Cases = []string{}
	}
	for _, phase := range []string{"green", "red"} {
		id := o.ID
		if phase == "red" {
			id += ".red"
		}
		n := node{id, o.Parent, phase, o.Owner, o.Outcome, hashValue(o), o.Cases}
		if prev, found := p.nodes[id]; found && prev.Identity != n.Identity {
			return fmt.Errorf("conflicting obligation %s", id)
		}
		p.nodes[id] = n
	}
	for _, dep := range o.Prerequisites {
		p.depend(o.ID+".red", dep, "required for "+o.Outcome)
	}
	p.depend(o.ID, o.ID+".red", "expected failure")
	p.depend(parent.ID, o.ID, "behaviour acceptance")
	return nil
}
