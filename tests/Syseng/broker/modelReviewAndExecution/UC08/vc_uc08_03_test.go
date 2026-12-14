// Code generated from a modeled verification fixture. DO NOT EDIT.
package verification_test

import (
	"testing"

	broker "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestVCUC0803(t *testing.T) {
	interrupted := []string{"readModel", "resolveSelection", "checkInputs", "checkStartBehaviour", "runScenario", "reportInterruption"}
	for _, example := range []uc08Example{
		{name: "missingLater", inputs: []string{"missingLater"}, reason: "missing downstream behaviour",
			trace: interrupted, observations: &broker.RunObservations{
				ActionOrder: []string{"begin"}, StateChanges: []string{"entered M::S missingLater"}, Outputs: []string{"M missingLater"},
			}},
		{name: "timedOut", inputs: []string{"timedOut"}, reason: "timer interrupted execution",
			trace: interrupted, observations: &broker.RunObservations{
				ActionOrder: []string{"begin", "sample"}, StateChanges: []string{"entered M::S timedOut"}, Outputs: []string{"M timedOut"},
			}},
		{name: "immediateStop", inputs: []string{"immediateStop"}, reason: "execution interrupted at start",
			trace: interrupted, observations: &broker.RunObservations{}},
	} {
		t.Run(example.name, func(t *testing.T) { uc08Check(t, example) })
	}
}
