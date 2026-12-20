package projectRecords

import (
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// The generated selector is the only producer of the default sequence.
func validInitialOrder(order bc.UC01DraftStageSchedule) bool {
	stages := order.EffectiveOrder
	if len(stages) < 2 || stages[0] != "Needs" || order.FinalStage != "Final validation" || stages[len(stages)-1] != order.FinalStage {
		return false
	}
	seen := make(map[string]bool, len(stages))
	for _, stage := range stages {
		if stage == "" || seen[stage] {
			return false
		}
		seen[stage] = true
	}
	return slices.Equal([]string(stages[:len(stages)-1]), []string(order.PendingStages))
}
