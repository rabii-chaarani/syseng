// Package revision identifies reviewed models and their installed projections.
package revision

const (
	Installed = "14333fddf17fd249c97500979a5e8cf7f789878049681a92afbdaa040ca57ffa"
	SYS14     = "b5be7612adf279ceab9cb81675a3a2aa029770e7155e8edf0dfb557cf20a3014"
	SYS17     = "afcdf5cd8b5d352e5d1991200ee092e1228def40b22f0eb09d0b07bb47d6788b"
)

// SYS17 changes stakeholder documentation only, preserving the SYS14 runtime.
func UsesSYS14Runtime(model string) bool {
	return model == SYS14 || model == SYS17
}

func Projection(model string) string {
	if UsesSYS14Runtime(model) {
		return Installed
	}
	return model
}
