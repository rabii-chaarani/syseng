package main

import (
	"fmt"
	"strings"

	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
)

func (p *graphPlan) contextualize(o discovery.Obligation) error {
	// The original use-case Green already owns aggregate acceptance.
	if strings.HasPrefix(o.ID, "Behavior.Aggregate.") {
		return nil
	}
	parent, ok := p.tasks[o.Parent]
	if !ok {
		return fmt.Errorf("unknown parent %s", o.Parent)
	}
	if parent.State == "completed" {
		p.historical(parent, o)
		return nil
	}
	if separatelyScoped(o) {
		return nil
	}
	if o.ID == o.Parent {
		return fmt.Errorf("behaviour shadows parent %s", o.ID)
	}
	return p.behaviour(o)
}
