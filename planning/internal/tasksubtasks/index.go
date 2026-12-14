// Index the authoritative parent IDs and Red ownership first. If the same
// implementation has competing Reds, the provenance of a child would be
// ambiguous and the caller can retain its last accepted breakdown.
// The parent ID set also reserves the identifiers already used for dispatch.
package tasksubtasks

import "fmt"

func indexSources(sources []Source) (map[string]bool, map[string]Source, error) {
	parents := make(map[string]bool, len(sources))
	reds := make(map[string]Source)
	for _, source := range sources {
		if source.ID == "" || parents[source.ID] {
			return nil, nil, fmt.Errorf("invalid or repeated subtask parent %q", source.ID)
		}
		parents[source.ID] = true
		if source.Phase == "red" && source.ImplementationTask != "" {
			if prior := reds[source.ImplementationTask]; prior.ID != "" {
				return nil, nil, fmt.Errorf("multiple Red owners for %s", source.ImplementationTask)
			}
			reds[source.ImplementationTask] = source
		}
	}
	return parents, reds, nil
}
