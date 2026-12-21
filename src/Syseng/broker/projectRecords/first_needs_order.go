package projectRecords

import (
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// Only the default order is eligible for the managed first-use reservation.
// A custom schedule belongs to the subsequent order selection workflow.
func validInitialOrder(order bc.UC01DraftStageSchedule) bool {
	const final = "Final validation"
	expected := []string{"Needs", "Use cases", "Requirements and verification planning",
		"Behaviour, architecture and interfaces", "Completed verification cases", final}
	return order.FinalStage == final && slices.Equal(order.EffectiveOrder, expected) &&
		slices.Equal(order.PendingStages, expected[:len(expected)-1])
}
