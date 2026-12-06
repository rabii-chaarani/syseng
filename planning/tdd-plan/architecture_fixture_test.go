package main

import "github.com/rabii-chaarani/syseng/planning/internal/nativequalification"

func architectureFixture(revision string, target nativequalification.Target, ownedCases []string) map[string]any {
	return map[string]any{
		"modelRevision": revision,
		"tasks":         architectureTasks(target, ownedCases),
	}
}

func architectureTasks(target nativequalification.Target, ownedCases []string) map[string]any {
	tasks := map[string]any{"Planning.UC02": useCaseTaskFixture(ownedCases)}
	// A receipt may trace the UC02 cases but does not own them.
	if target.Full != "" {
		tasks[target.Full] = nativeTaskFixture(target)
	}
	return tasks
}

func useCaseTaskFixture(ownedCases []string) map[string]any {
	// Keeping IDs on this task preserves the original verification-case owner.
	return map[string]any{
		"group": "Planning", "label": "Prove approved Planning behavior", "outcome": "Prove approved Planning behavior",
		"model": []string{"SysengRequirements::UC02"}, "prerequisites": []string{},
		"verificationCases": ownedCases,
	}
}
