package main

import (
	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
)

func (p *graphPlan) historical(parent taskSummary, o discovery.Obligation) {
	if o.Unresolved == "" {
		return
	}
	check := parent.WorkItem + ".check"
	if _, ok := p.tasks[check]; ok {
		p.resolve(check, o.ID, o.Unresolved)
	}
}

func separatelyScoped(o discovery.Obligation) bool {
	if o.Parent != "DesignControl.UC01" || len(o.Cases) != 1 {
		return false
	}
	switch o.Cases[0] {
	case "VC-UC01-05", "VC-UC01-06", "VC-UC01-09":
		return true
	}
	return false
}
