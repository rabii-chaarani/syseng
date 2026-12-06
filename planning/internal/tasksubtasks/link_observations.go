// A matching observation inherits the Red's generated scope ID. Phase
// preparation has its own purpose and is excluded from the replay links.
// Matching by ID lets each phase retain the case order of its approved scope.
package tasksubtasks

func linkObservations(red, green []Step, redPreparation string) {
	byID := make(map[string]*Step, len(red))
	for i := range red {
		byID[red[i].ID] = &red[i]
	}
	delete(byID, redPreparation)
	for i := range green {
		step := &green[i]
		if match := byID[redObservationID(*step)]; match != nil {
			linkObservation(match, step)
		}
	}
}
