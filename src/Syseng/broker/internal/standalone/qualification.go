package standalone

import (
	"maps"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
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
