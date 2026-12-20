package acceptance

import (
	"strings"

	"github.com/rabii-chaarani/syseng/planning/internal/tasksubtasks"
)

// Enrich only the displayed steps. The original groups remain receipt inputs.
func (b Brief) Describe(steps []tasksubtasks.Step) {
	for i, step := range steps {
		if b.Gap != "" {
			steps[i].Acceptance = "Blocked. " + b.Gap
			continue
		}
		if strings.HasSuffix(strings.TrimSuffix(step.ID, ".red"), ".prepare") {
			continue
		}
		for _, c := range b.Criteria {
			if step.VerificationCase == "" || c.Case == "" || step.VerificationCase == c.Case {
				steps[i].Acceptance += "\n" + c.Source + "\n" + c.Condition + "\n" + c.Expected
			}
		}
	}
}
