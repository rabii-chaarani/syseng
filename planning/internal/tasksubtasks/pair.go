// Pair only groups backed by an existing Green and its recorded Red owner.
// A reference on another task does not grant it ownership of an observation.
package tasksubtasks

func linkPairs(groups map[string][]Step, reds map[string]Source, sources []Source) {
	for _, green := range sources {
		red := reds[green.ID]
		if green.Phase == "green" && red.ID != "" {
			linkObservations(groups[red.ID], groups[green.ID], red.stepID("prepare"))
		}
	}
}
