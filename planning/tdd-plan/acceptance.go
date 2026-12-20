package main

import (
	"fmt"
	"github.com/rabii-chaarani/syseng/planning/internal/acceptance"
)

// addAcceptance replaces caller-supplied acceptance metadata on projected tasks.
func addAcceptance(tasks map[string]*taskRecord, pin string) error {
	for _, greenID := range sortedTaskKeys(tasks) {
		green := tasks[greenID]
		phase, err := taskText(green, "phase")
		if err != nil {
			return fmt.Errorf("task %s: %w", greenID, err)
		}
		if phase != "green" {
			continue
		}
		red := tasks[greenID+".red"]
		if red == nil {
			return fmt.Errorf("task %s has no Red acceptance owner", greenID)
		}
		model, valid := modelStrings(red, "model")
		if !valid {
			return fmt.Errorf("task %s has no model trace", greenID)
		}
		cases, err := taskStrings(red, "verificationCases")
		if err != nil {
			return fmt.Errorf("task %s Red: %w", greenID, err)
		}
		brief := acceptance.Resolve(pin, greenID, model, cases)
		if n, ok := acceptance.Native(greenID); ok {
			group, _ := taskText(red, "group")
			behavior, _ := taskText(red, "expectedBehavior")
			if group != "DesktopDeployment" || behavior != n.Behavior {
				brief = acceptance.Brief{Gap: "native owner or outcome differs from the reviewed scope"}
			}
		}
		if err := setAcceptance(brief, red, green); err != nil {
			return err
		}
	}
	return nil
}
func setAcceptance(brief acceptance.Brief, red, green *taskRecord) error {
	for _, task := range []*taskRecord{red, green} {
		for name, value := range map[string]any{
			"expectedBehavior": brief.Behavior, "acceptanceCriteria": brief.Criteria,
			"acceptanceArtifact": brief.Artifact, "acceptanceId": brief.ID, "acceptanceGap": brief.Gap,
		} {
			if err := setTaskField(task, name, value); err != nil {
				return fmt.Errorf("task %s acceptance: %w", brief.Scope, err)
			}
		}
	}
	return nil
}
