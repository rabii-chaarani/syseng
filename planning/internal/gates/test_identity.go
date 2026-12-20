package gates

import "fmt"

func validatePair(green, red *receipt) error {
	if green.Scope != red.Scope {
		return fmt.Errorf("Green and Red scope must match exactly")
	}
	if green.Model != red.Model {
		return fmt.Errorf("Green and Red approved model pins must match exactly")
	}
	g, r := green.Green, red.Red
	if g.AcceptanceID != r.AcceptanceID || g.Acceptance != r.Acceptance {
		return fmt.Errorf("Green must use the exact approved acceptance artifact from Red")
	}
	if g.TestID != r.TestID || g.TestCommand != r.TestCommand || g.TestSource != r.TestSource {
		return fmt.Errorf("Green must rerun the exact test identity and source recorded by Red")
	}
	return nil
}
