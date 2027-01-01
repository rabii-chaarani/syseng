package standalone

import (
	"encoding/json"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"maps"
)

// The signed deployment pins the independently reviewed source inventory,
// simulation inputs and expected observations outside the agent request.
type Qualification struct {
	Design                 string
	Revision               string
	Fingerprint            string
	Files                  []Artifact
	Scenarios              []Scenario
	Rules                  string
	Queries                []string
	ExpectedTrace          string
	ArchitectureAssessment *Assessment `json:",omitempty"`
	SimplicityAssessment   *Assessment `json:",omitempty"`
}

// The signed verdict applies only to the exact query report pinned above.
type Assessment struct {
	Query   string
	Verdict string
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
	PolicyRevision         string `json:",omitempty"`
	ScenarioPolicyRevision string
	AgreementKey           string
	ScenarioOrigin         api.DecisionRoute `json:",omitempty"`
	FinalOrigin            api.DecisionRoute `json:",omitempty"`
	Terms                  []Scenario        `json:",omitempty"`
	Key                    string
	Parent                 string
	Assembly               string
	Qualification          string
	Reviewer               api.AuthenticatedCaller
	Phase                  string
	Attempt                string
	Outcomes               []map[string]string
	Presentation           json.RawMessage
}

func (c Checkpoint) Matches(terms []Scenario) bool {
	if len(terms) == 0 || len(c.Outcomes) != len(terms) {
		return false
	}
	for i, s := range terms {
		if len(s.Expected) == 0 || !maps.Equal(c.Outcomes[i], s.Expected) {
			return false
		}
	}
	return true
}

// DesignSnapshot holds protected records from one read transaction.
type DesignSnapshot struct {
	History  []Revision
	Current  Checkpoint
	Settings api.ApprovalSettings
}
