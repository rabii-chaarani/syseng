package acceptance

import "strings"

func (b *Brief) includeWorkflow(model []string) {
	uc := strings.Split(b.Criteria[0].Case, "-")[1]
	for _, role := range []string{"Workflow", "Lifecycle"} {
		source := b.binding(uc, role, model)
		if source == "" || lifecycleOutcomes[uc] == "" {
			b.Gap = "missing or ambiguous approved " + role + " for " + b.Scope
			return
		}
		b.Behavior += "\n" + source + " — " + approved.Workflows[source]
		if role == "Lifecycle" {
			b.Criteria = append(b.Criteria, Criterion{Source: source, Condition: "Trace each applicable case from entry through reply retention and the resulting state. " + approved.Workflows[source], Expected: lifecycleOutcomes[uc]})
			b.Behavior += " " + lifecycleOutcomes[uc]
		}
	}
}

func (b Brief) binding(uc, role string, model []string) string {
	// Reconciled single-case tasks inherit the verified case owner's lifecycle.
	if strings.HasPrefix(b.Scope, "Behavior.") {
		model = nil
		for name := range approved.Workflows {
			if name != "SysengUC01Lifecycle::UC01SubmissionEvaluation" {
				model = append(model, name)
			}
		}
	}
	source := ""
	for _, name := range model {
		if strings.HasPrefix(name, "Syseng"+uc+role+"::") && approved.Workflows[name] != "" {
			if source != "" {
				return ""
			}
			source = name
		}
	}
	return source
}
