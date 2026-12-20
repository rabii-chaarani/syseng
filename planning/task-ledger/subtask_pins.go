// Record model, plan, scaffold, and native calculation identities in the
// amendment digest. Some older ledgers omit the optional source pins.
package main

func taskSubtaskPins(metadata map[string]string) map[string]string {
	pins := make(map[string]string)
	for _, name := range []string{"model_revision", "plan_sha256", "base_plan_sha256", "verification_scaffold_sha256", "base_native_calculation_sha256"} {
		if value, present := metadata[name]; present {
			pins[name] = value
		}
	}
	return pins
}
