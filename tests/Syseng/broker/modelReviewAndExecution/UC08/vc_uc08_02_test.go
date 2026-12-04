// Code generated from a modeled verification fixture. DO NOT EDIT.
package verification_test

import "testing"

func TestVCUC0802(t *testing.T) {
	for _, example := range []uc08Example{
		{name: "unreadable", inputs: []string{"unreadable"}, reason: "cannot read M",
			trace: []string{"readModel", "reportUnreadable"}},
		{name: "unresolved", inputs: []string{"unresolved"}, reason: "no scenario S",
			trace: []string{"readModel", "resolveSelection", "reportSelection"}},
		{name: "missingInput", inputs: []string{"missingInput"}, reason: "missing input speed",
			trace: []string{"readModel", "resolveSelection", "checkInputs", "reportMissingInput"}},
		{name: "missingBehaviour", inputs: []string{"missingBehaviour"}, reason: "missing start action",
			trace: []string{"readModel", "resolveSelection", "checkInputs", "checkStartBehaviour", "reportMissingBehaviour"}},
		{name: "multipleBlockers", inputs: []string{"unreadable", "unresolved"}, reason: "cannot read M",
			trace: []string{"readModel", "reportUnreadable"}},
	} {
		t.Run(example.name, func(t *testing.T) { uc08Check(t, example) })
	}
}
