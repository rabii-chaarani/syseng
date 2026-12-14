package main

import (
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
)

func toDiscoveryTasks(tasks map[string]*taskRecord) ([]discovery.Task, error) {
	discoveryTasks := make([]discovery.Task, 0, len(tasks))
	for _, id := range sortedTaskKeys(tasks) {
		task, err := toDiscoveryTask(id, tasks[id])
		if err != nil {
			return nil, fmt.Errorf("task %s: %w", id, err)
		}
		discoveryTasks = append(discoveryTasks, task)
	}
	return discoveryTasks, nil
}

func toDiscoveryTask(id string, record *taskRecord) (discovery.Task, error) {
	phase, err := optionalJSONString(record.fields, "phase")
	if err != nil {
		return discovery.Task{}, err
	}
	group, err := optionalJSONString(record.fields, "group")
	if err != nil {
		return discovery.Task{}, err
	}
	cases, err := optionalStrings(record, "verificationCases")
	if err != nil {
		return discovery.Task{}, err
	}
	prerequisites, err := taskStrings(record, "prerequisites")
	if err != nil {
		return discovery.Task{}, err
	}
	return discovery.Task{ID: id, Phase: phase, Group: group, Cases: cases, Prerequisites: prerequisites}, nil
}
