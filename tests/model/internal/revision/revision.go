// Package revision identifies reviewed models and their installed projections.
package revision

const (
	Installed             = "14333fddf17fd249c97500979a5e8cf7f789878049681a92afbdaa040ca57ffa"
	SYS14                 = "b5be7612adf279ceab9cb81675a3a2aa029770e7155e8edf0dfb557cf20a3014"
	SYS17                 = "8ff41664de9653d2e9252b28bf6cb3c6d7d5adc20aee2fcac2f4448f12959d7f"
	SharedUseCases        = "377eba40034fbb557636742e41480540de9bf7c2e5f5f434188911c9157f4378"
	MCPUseCases           = "1ebb581acf1b40edd4f16db0f7300a8ae2e35503b96e85db7bfbcd02f858726b"
	SharedRequirements    = "af76a7d448b88e3f191ba04dde52fff2f16e8546c14ad8d22b6cbc787f544a55"
	SharedCases           = "4edbae4fc8845c4469c9ef63ebe628f2564d5ae90d637ea427f19a63c7d372d1"
	ReviewRouting         = "cc63fa4e3d97213df45d3f05068f1c1c603b71ac3fdc6260d62cc810620cf8f6"
	DecisionLifecycle     = "de7a7f5652b14de8a683cbd4e10fc1292d1316f8f15f6b0816660b15dc599761"
	WorkspaceArchitecture = "d0e8ad767e421efc57aa38f5d99082600e2b0b9571834284561f32ff77e155ee"
	WorkspaceInterfaces   = "5f1dba5af32ed1e1053f43de17f64b688220d97de850631150a45c05024e633e"
	PortableWorkspace     = "8ecafaec3ff8a9d92b668f6e83825d93f54412b6d23b0e624c3d6ec7102d6381"
	WorkspaceOrder        = "91e95bd5a3577bf8631c90a8856dedc875167ba21f3cfb4f4e3071ccc95408d9"
	ModelViewer           = "6dac64c3063e534f8ff026449d458de39f69e14a586b5c0223ead3c65e30dca8"
	WorkspaceCases        = "a68ef736c8caeec9f455df47d727ab155c3f0d2171ec1ed9d43e00276559c699"
	WorkspaceBehaviour    = "736d67527fc9553850cf62491ad0b171f4e2ad29f3c8a22f5ee6bd85c32a4448"
	EnrolledViewer        = "c12b3d246aaea07f3b55e86b179c060c8aa4d90ee6bbd096d4a08811234b0ef0"
	ExaminationViewer     = "173cfe2b1dccd2fc8f8bc0bdb817df7251d35c1ee1db7ffe2c922b1f2a96f3b2"
)

// Each revision must also pass the exact contract and owner audits.
func UsesSYS14Runtime(model string) bool {
	return model == SYS14 || model == SYS17 || model == SharedUseCases || model == MCPUseCases ||
		model == SharedRequirements || model == SharedCases || model == ReviewRouting ||
		model == WorkspaceCases || model == WorkspaceBehaviour ||
		model == DecisionLifecycle || model == WorkspaceArchitecture || HasWorkspaceContracts(model)
}

func Projection(model string) string {
	if UsesSYS14Runtime(model) {
		return Installed
	}
	return model
}

// HasWorkspaceContracts identifies the reviewed SolidJS workspace wire shape.
func HasWorkspaceContracts(model string) bool {
	return model == WorkspaceInterfaces || model == PortableWorkspace || model == WorkspaceOrder || model == ModelViewer || model == EnrolledViewer || model == ExaminationViewer
}
