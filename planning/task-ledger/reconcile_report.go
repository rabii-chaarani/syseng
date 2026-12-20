package main

// The proposed revision and exact changes are returned by both audit and
// application, so the migration transcript can be compared without SQL.
type planReport struct {
	Assessed           int               `json:"acceptance_assessed,omitempty"`
	AcceptanceHolds    map[string]string `json:"acceptance_holds,omitempty"`
	HistoricalFindings map[string]string `json:"historical_findings,omitempty"`
	Successors         map[string]string `json:"successors,omitempty"`
	Approved           string            `json:"approved_model"`
	Dispositions       map[string]string `json:"outside_after,omitempty"`
	Revision           string            `json:"revision"`
	Original           int               `json:"original_tasks"`
	Missing            int               `json:"missing_subtasks"`
	Added              []string          `json:"added,omitempty"`
	Superseded         []string          `json:"superseded,omitempty"`
	Edges              []link            `json:"added_edges,omitempty"`
	Removed            []link            `json:"removed_edges,omitempty"`
	Suspended          []string          `json:"suspended,omitempty"`
	Outside            []string          `json:"outside_before,omitempty"`
	Reasons            map[string]string `json:"resolutions"`
	Model              string            `json:"model_revision"`
	Source             string            `json:"tree_sha256"`
	Manifest           string            `json:"manifest_revision"`
}
type link struct{ Consumer, Producer, Reason string }
type node struct {
	ID, Parent, Kind, Owner, Outcome, Identity string
	Cases                                      []string
}
