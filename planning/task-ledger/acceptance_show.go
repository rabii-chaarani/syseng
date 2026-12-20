package main

import (
	"github.com/rabii-chaarani/syseng/planning/internal/acceptance"
)

func presentBrief(result any, b *acceptance.Brief) any {
	if b == nil {
		return result
	}
	switch v := result.(type) {
	case taskView:
		v.Brief = b
		if v.State != "completed" {
			v.ExpectedBehavior = &b.Behavior
		}
		return v
	case taskDetailWithSubtasksView:
		v.Brief = b
		if v.State != "completed" {
			v.ExpectedBehavior = &b.Behavior
		}
		if v.State != "completed" {
			b.Describe(v.Subtasks)
		}
		return v
	}
	return result
}
