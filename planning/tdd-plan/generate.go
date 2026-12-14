package main

import (
	"os"
	"path/filepath"
)

// Keep the snapshot alive until both OpenSysML calculations and schedule validation finish.
// The output JSON is assembled only from the same bytes whose hashes are recorded in its envelope.
// generate keeps model validation before source generation and output creation.
func generate(root, sysml string, base, scaffold []byte, components bool) (generatedPlan, error) {
	prepared, err := preparePlan(root, base, scaffold, components)
	if err != nil {
		return generatedPlan{}, err
	}
	defer prepared.snapshot.cleanup()
	linear, batches, err := orderPlan(sysml, prepared.snapshot.files, prepared.tasks)
	if err != nil {
		return generatedPlan{}, err
	}
	manifest, err := os.ReadFile(filepath.Join(root, ".opensysml-go.json"))
	if err != nil {
		if !os.IsNotExist(err) {
			return generatedPlan{}, err
		}
		manifest = nil
	}
	behaviors, err := discoverPlanBehaviors(prepared.tasks, prepared.snapshot.revision, manifest)
	if err != nil {
		return generatedPlan{}, err
	}
	plan, err := assemblePlan(prepared.snapshot.revision, base, scaffold, prepared.tasks, linear, batches)
	if err != nil {
		return generatedPlan{}, err
	}
	plan.BehaviorObligations = behaviors
	return plan, nil
}
