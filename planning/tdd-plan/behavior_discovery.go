package main

import (
	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
)

func discoverPlanBehaviors(tasks map[string]*taskRecord, modelRevision string, manifest []byte) ([]discovery.Obligation, error) {
	pinnedModel, err := manifestModelRevision(manifest)
	if err != nil {
		return nil, err
	}
	discoveryTasks, err := toDiscoveryTasks(tasks)
	if err != nil {
		return nil, err
	}
	obligations, err := discovery.Project(discoveryTasks, manifest)
	if err != nil {
		return nil, err
	}
	if pinnedModel != "" && pinnedModel != modelRevision {
		for index := range obligations {
			obligations[index].Unresolved = combineUnresolved(
				obligations[index].Unresolved,
				"generated Go manifest model revision does not match the frozen model snapshot",
			)
		}
	}
	return obligations, nil
}
