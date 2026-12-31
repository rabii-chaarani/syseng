// Package revision identifies reviewed models and their installed projections.
package revision

const (
	Installed          = "14333fddf17fd249c97500979a5e8cf7f789878049681a92afbdaa040ca57ffa"
	SYS14              = "b5be7612adf279ceab9cb81675a3a2aa029770e7155e8edf0dfb557cf20a3014"
	SYS17              = "8ff41664de9653d2e9252b28bf6cb3c6d7d5adc20aee2fcac2f4448f12959d7f"
	SharedUseCases     = "377eba40034fbb557636742e41480540de9bf7c2e5f5f434188911c9157f4378"
	SharedRequirements = "af76a7d448b88e3f191ba04dde52fff2f16e8546c14ad8d22b6cbc787f544a55"
	SharedCases        = "49b7aa819a8f0d3adf36ddcf1770ede7ca984225b45498ad56ac33a62e9b1512"
)

// These revisions retain the same executable model and runtime.
func UsesSYS14Runtime(model string) bool {
	return model == SYS14 || model == SYS17 || model == SharedUseCases || model == SharedRequirements || model == SharedCases
}

func Projection(model string) string {
	if UsesSYS14Runtime(model) {
		return Installed
	}
	return model
}
