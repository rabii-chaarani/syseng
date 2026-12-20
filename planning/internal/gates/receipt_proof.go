package gates

import "fmt"

func validateSingleProof(value *receipt, phase string) error {
	proofs := map[string]bool{
		"red":          value.Red != nil,
		"green":        value.Green != nil,
		"verification": value.Verification != nil,
		"resolution":   value.Resolution != nil,
		"draft":        value.Draft != nil,
		"merge":        value.Merge != nil,
		"release":      value.Release != nil,
	}
	present := 0
	for _, exists := range proofs {
		if exists {
			present++
		}
	}
	if present != 1 {
		return fmt.Errorf("%s receipt must contain exactly one phase proof", phase)
	}
	if !proofs[phase] {
		return fmt.Errorf("%s receipt contains a different phase proof", phase)
	}
	return nil
}
