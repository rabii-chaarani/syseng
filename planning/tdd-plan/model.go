// The plan generator works from a disposable copy of the model. That copy
// keeps the revision reported in the plan tied to the bytes seen by
// OpenSysML, even if the checkout changes during the calculation.
// Snapshot creation cleans up an incomplete copy. On success the caller
// takes ownership of the copy and removes it after the generator runs.
package main

import "os"

type modelSnapshot struct {
	revision string
	files    []string
	dir      string
}

func snapshotModel(root string) (modelSnapshot, error) {
	sources, err := modelSources(root)
	if err != nil {
		return modelSnapshot{}, err
	}
	directory, err := os.MkdirTemp("", "syseng-tdd-model-")
	if err != nil {
		return modelSnapshot{}, err
	}
	snapshot := modelSnapshot{dir: directory}
	snapshot.files, snapshot.revision, err = copyModel(root, directory, sources)
	if err != nil {
		snapshot.cleanup()
		return modelSnapshot{}, err
	}
	return snapshot, nil
}

func (snapshot modelSnapshot) cleanup() {
	_ = os.RemoveAll(snapshot.dir)
}
