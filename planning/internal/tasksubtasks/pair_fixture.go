// Match the aggregate review only to a single generic Red check. A set of
// owned case observations stays linked through the parent rather than
// assigning one of those cases as the entire aggregate's Red.
package tasksubtasks

import "strings"

func redObservationID(green Step) string {
	if parent, ok := strings.CutSuffix(green.ID, ".review"); ok && green.VerificationCase == "" {
		return parent + ".check.red"
	}
	return green.ID + ".red"
}

// The paired replay uses the original typed Red fixture if one was recorded.
func linkObservation(red, green *Step) {
	red.PairedTask, green.PairedTask = green.ID, red.ID
	green.Prerequisites = append(green.Prerequisites, red.ID)
	if red.FixturePath != "" {
		green.FixturePath = red.FixturePath
	}
}
