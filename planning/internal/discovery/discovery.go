// Package discovery derives behavior obligations from the approved task graph
// and the generated model verification manifest.
package discovery

import (
	"slices"
	"strings"
)

// Task is the portion of an existing plan task needed for behavior discovery.
type Task struct {
	ID            string   `json:"id"`
	Phase         string   `json:"phase"`
	Group         string   `json:"group"`
	Cases         []string `json:"cases"`
	Prerequisites []string `json:"prerequisites"`
}

// Obligation describes one model-backed verification behavior or its aggregate.
// An empty Unresolved means the available inputs establish the obligation.
type Obligation struct {
	ID            string   `json:"id"`
	Parent        string   `json:"parent"`
	Owner         string   `json:"owner"`
	Outcome       string   `json:"outcome"`
	Cases         []string `json:"cases"`
	Prerequisites []string `json:"prerequisites"`
	Unresolved    string   `json:"unresolved"`
}

// Discover emits one obligation per explicitly assigned verification case and
// one aggregate when a Green parent owns multiple cases. It keeps model and
// test metadata attached to a single case instead of inferring action links
// from shared use-case or component names.
func Discover(tasks []Task, manifest []byte) ([]Obligation, error) {
	parsed, err := decodeManifest(manifest)
	if err != nil {
		return nil, err
	}
	return discover(tasks, parsed)
}

func discover(tasks []Task, manifest generatedManifest) ([]Obligation, error) {
	verification, err := indexVerification(manifest.Verification)
	if err != nil {
		return nil, err
	}
	taskByID, err := indexTasks(tasks)
	if err != nil {
		return nil, err
	}
	parents, err := greenParents(tasks)
	if err != nil {
		return nil, err
	}
	inputs := caseInputs{
		verification: verification,
		tasks:        taskByID,
		behaviorIDs:  caseBehaviorIDs(parents),
		cycleTasks:   cyclicTasks(taskByID),
		manifest:     manifest,
	}
	var obligations []Obligation
	for _, parent := range parents {
		obligations = append(obligations, inputs.parentObligations(parent)...)
	}
	slices.SortFunc(obligations, func(a, b Obligation) int { return strings.Compare(a.ID, b.ID) })
	return obligations, nil
}

func (inputs caseInputs) parentObligations(parent Task) []Obligation {
	caseIDs := slices.Clone(parent.Cases)
	slices.Sort(caseIDs)
	items := make([]Obligation, 0, len(caseIDs))
	for _, caseID := range caseIDs {
		items = append(items, inputs.caseObligation(parent, caseID))
	}
	if len(items) > 1 {
		items = append(items, aggregateObligation(parent, items, inputs.tasks))
	}
	return items
}
