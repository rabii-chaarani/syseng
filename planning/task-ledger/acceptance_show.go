package main

import (
	"github.com/rabii-chaarani/syseng/planning/internal/acceptance"
)

func (t *taskView) presentAcceptance(b *acceptance.Brief) {
	t.Brief = b
	if t.State != "completed" {
		t.ExpectedBehavior = &b.Behavior
	} else if b.Gap != "" || b.ID == "" {
		return
	}
	if n, ok := acceptance.Native(b.Scope); ok && b.Model == n.Model {
		t.ModelRevision = b.Model
	}
}

func presentBrief(result any, b *acceptance.Brief) any {
	if b == nil {
		return result
	}
	switch v := result.(type) {
	case taskView:
		v.presentAcceptance(b)
		return v
	case taskDetailWithSubtasksView:
		v.presentAcceptance(b)
		if v.State != "completed" {
			b.Describe(v.Subtasks)
		}
		return v
	}
	return result
}
