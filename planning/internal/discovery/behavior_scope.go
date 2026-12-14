package discovery

import "slices"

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
	parsed, err := decodeManifest(manifest)
	if err != nil {
		return nil, err
	}
	items, err := discover(inputs, parsed)
	if err != nil {
		return nil, err
	}
	return groupProcedures(items, parsed.Verification), nil
}
