// Package revision identifies reviewed models and their installed projections.
package revision

const (
	Installed = "14333fddf17fd249c97500979a5e8cf7f789878049681a92afbdaa040ca57ffa"
	SYS14     = "b5be7612adf279ceab9cb81675a3a2aa029770e7155e8edf0dfb557cf20a3014"
)

func Projection(model string) string {
	if model == SYS14 {
		return Installed
	}
	return model
}
