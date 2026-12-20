package discovery

import "fmt"

// A procedure run at the same allocated owner and test boundary gives one
// observable verdict. Group multiple case links to that same exercise. Never
// group on shared file names or use-case prefixes alone.
func groupProcedures(items []Obligation, cases []verificationRecord) []Obligation {
	result, aliases := mergeProcedures(items, cases)
	for i := range result {
		result[i].Prerequisites = rewritePrerequisiteAliases(result[i].Prerequisites, aliases)
	}
	return result
}

func mergeProcedures(items []Obligation, cases []verificationRecord) ([]Obligation, map[string]string) {
	byCase := map[string]verificationRecord{}
	for _, c := range cases {
		byCase[c.ID] = c
	}
	grouped := map[string]int{}
	aliases := map[string]string{}
	var result []Obligation
	for _, o := range items {
		if len(o.Cases) == 1 && o.Unresolved == "" {
			key := procedureKey(o, byCase[o.Cases[0]])
			if i, exists := grouped[key]; exists {
				result[i].Cases = append(result[i].Cases, o.Cases...)
				result[i].Outcome += " " + o.Outcome
				aliases[o.ID+".green"] = result[i].ID + ".green"
				continue
			}
			grouped[key] = len(result)
		}
		result = append(result, o)
	}
	return result, aliases
}

func procedureKey(obligation Obligation, record verificationRecord) string {
	return fmt.Sprintf("%q/%q/%q/%q/%q", obligation.Parent, obligation.Owner, record.Procedure, record.Model, obligation.Prerequisites)
}
