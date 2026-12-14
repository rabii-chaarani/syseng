package discovery

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Project uses the paired Red to determine which cases the owner must prove.
// Other Green references describe integration checks, not new behaviour.
func Project(tasks []Task, manifest []byte) ([]Obligation, error) {
	inputs := slices.Clone(tasks)
	index, err := indexTasks(inputs)
	if err != nil {
		return nil, err
	}
	for i, t := range inputs {
		if t.Phase != "green" {
			continue
		}
		red, ok := index[t.ID+".red"]
		if ok && red.Phase == "red" {
			inputs[i].Cases = slices.Clone(red.Cases)
			inputs[i].Prerequisites = slices.Clone(red.Prerequisites)
		}
	}
	return FromOwnedCases(inputs, manifest)
}

func FromOwnedCases(inputs []Task, manifest []byte) ([]Obligation, error) {
	items, err := Discover(inputs, manifest)
	if err != nil {
		return nil, err
	}
	parsed, err := decodeManifest(manifest)
	if err != nil {
		return nil, err
	}
	return groupProcedures(items, parsed.Verification), nil
}

// A procedure run at the same allocated owner and test boundary gives one
// observable verdict. Group multiple case links to that same exercise. Never
// group on shared file names or use-case prefixes alone.
func groupProcedures(items []Obligation, cases []verificationRecord) []Obligation {
	byCase := map[string]verificationRecord{}
	for _, c := range cases {
		byCase[c.ID] = c
	}
	grouped := map[string]int{}
	aliases := map[string]string{}
	var result []Obligation
	for _, o := range items {
		if len(o.Cases) != 1 || o.Unresolved != "" {
			result = append(result, o)
			continue
		}
		c := byCase[o.Cases[0]]
		key := fmt.Sprintf("%q/%q/%q/%q/%q", o.Parent, o.Owner, c.Procedure, c.Model, o.Prerequisites)
		if i, exists := grouped[key]; exists {
			result[i].Cases = append(result[i].Cases, o.Cases...)
			result[i].Outcome += " " + o.Outcome
			aliases[o.ID+".green"] = result[i].ID + ".green"
			continue
		}
		grouped[key] = len(result)
		result = append(result, o)
	}
	for i, o := range result {
		for j, key := range o.Prerequisites {
			if alias, ok := aliases[key]; ok {
				o.Prerequisites[j] = alias
			}
		}
		result[i].Prerequisites = uniqueStrings(o.Prerequisites)
		if strings.HasPrefix(o.ID, "Behavior.Aggregate.") {
			sort.Strings(result[i].Cases)
		}
	}
	return result
}
