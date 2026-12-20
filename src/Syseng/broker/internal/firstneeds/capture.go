package firstneeds

// Capture is minted only in broker composition after the generated owner
// has observed both actions on a complete governed interview.
type Capture struct{ invocation string }

func Completed(id string) Capture        { return Capture{invocation: id} }
func (c Capture) Matches(id string) bool { return id != "" && id == c.invocation }
