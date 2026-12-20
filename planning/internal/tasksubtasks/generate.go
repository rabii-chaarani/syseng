// Generate retains every original task as a key. Distinct group definitions
// can be added to a ledger snapshot without allocating new parent records.
package tasksubtasks

// Generate projects a deterministic ordered group for each current parent.
func Generate(sources []Source) (map[string][]Step, error) {
	parents, reds, err := indexSources(sources)
	if err != nil {
		return nil, err
	}
	groups := make(map[string][]Step, len(sources))
	for _, source := range sources {
		groups[source.ID] = source.group(reds[source.ID])
	}
	if err := validateStepIDs(groups, parents); err != nil {
		return nil, err
	}
	linkPairs(groups, reds, sources)
	return groups, nil
}
