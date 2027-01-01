// Package revision identifies reviewed models and their installed projections.
package revision

const (
	Installed      = "14333fddf17fd249c97500979a5e8cf7f789878049681a92afbdaa040ca57ffa"
	SYS14          = "b5be7612adf279ceab9cb81675a3a2aa029770e7155e8edf0dfb557cf20a3014"
	SYS17          = "8ff41664de9653d2e9252b28bf6cb3c6d7d5adc20aee2fcac2f4448f12959d7f"
	SharedUseCases = "1ebb581acf1b40edd4f16db0f7300a8ae2e35503b96e85db7bfbcd02f858726b"
	WorkspaceCases = "a68ef736c8caeec9f455df47d727ab155c3f0d2171ec1ed9d43e00276559c699"
)

// These revisions retain the same executable model and runtime.
func UsesSYS14Runtime(model string) bool {
	return model == SYS14 || model == SYS17 || model == SharedUseCases || model == WorkspaceCases
}

func Projection(model string) string {
	if UsesSYS14Runtime(model) {
		return Installed
	}
	return model
}
