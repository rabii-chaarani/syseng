package standalone

import (
	"encoding/json"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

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

// DesignSnapshot holds protected records from one read transaction.
type DesignSnapshot struct {
	History  []Revision
	Current  Checkpoint
	Settings api.ApprovalSettings
}
