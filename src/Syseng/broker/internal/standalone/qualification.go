package standalone

import (
	"encoding/json"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// The signed deployment pins the independently reviewed source inventory,
// simulation inputs and expected observations outside the agent request.
type Qualification struct {
	Design        string
	Revision      string
	Fingerprint   string
	Files         []Artifact
	Scenarios     []Scenario
	Rules         string
	Queries       []string
	ExpectedTrace string
}
type Artifact struct {
	Path   string
	SHA256 string
	Parts  []api.UC01ModelPart
}
type Scenario struct {
	Name     string
	Schedule string
	Inputs   string
	Expected map[string]string
}

// Checkpoint is scoped to one project, principal, profile and immutable design.
type Checkpoint struct {
	Key           string
	Parent        string
	Assembly      string
	Qualification string
	Reviewer      api.AuthenticatedCaller
	Phase         string
	Attempt       string
	Outcomes      []map[string]string
	Presentation  json.RawMessage
}
