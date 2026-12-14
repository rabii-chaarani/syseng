package main

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
)

func discoverPlanBehaviors(tasks map[string]*taskRecord, modelRevision string, manifest []byte) ([]discovery.Obligation, error) {
	var pin struct {
		Model string `json:"model"`
	}
	if len(bytes.TrimSpace(manifest)) != 0 {
		if err := json.Unmarshal(manifest, &pin); err != nil {
			return nil, fmt.Errorf("read generated Go manifest model pin: %w", err)
		}
	}
	discoveryTasks := make([]discovery.Task, 0, len(tasks))
	for _, id := range sortedTaskKeys(tasks) {
		task := tasks[id]
		phase, err := optionalJSONString(task.fields, "phase")
		if err != nil {
			return nil, fmt.Errorf("task %s: %w", id, err)
		}
		group, err := optionalJSONString(task.fields, "group")
		if err != nil {
			return nil, fmt.Errorf("task %s: %w", id, err)
		}
		cases, err := optionalStrings(task, "verificationCases")
		if err != nil {
			return nil, fmt.Errorf("task %s: %w", id, err)
		}
		prerequisites, err := taskStrings(task, "prerequisites")
		if err != nil {
			return nil, fmt.Errorf("task %s: %w", id, err)
		}
		discoveryTasks = append(discoveryTasks, discovery.Task{
			ID: id, Phase: phase, Group: group, Cases: cases, Prerequisites: prerequisites,
		})
	}
	obligations, err := discovery.Project(discoveryTasks, manifest)
	if err != nil {
		return nil, err
	}
	if pin.Model != "" && pin.Model != modelRevision {
		for index := range obligations {
			obligations[index].Unresolved = combineUnresolved(
				obligations[index].Unresolved,
				"generated Go manifest model revision does not match the frozen model snapshot",
			)
		}
	}
	return obligations, nil
}

func combineUnresolved(existing, additional string) string {
	if existing == "" {
		return additional
	}
	return existing + "; " + additional
}
