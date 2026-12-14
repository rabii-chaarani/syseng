package gates

import "fmt"

type deliveryPhase struct {
	scopeKind string
	validate  func(*receipt, string) error
}

var deliveryPhases = map[string]deliveryPhase{
	"red":          {"task", func(r *receipt, _ string) error { return validateRed(r.Red) }},
	"green":        {"task", validatePairedGreen},
	"verification": {"task", func(r *receipt, _ string) error { return validateVerification(r.Verification) }},
	"resolution":   {"", func(r *receipt, _ string) error { return validateResolution(r.Resolution) }},
	"draft":        {"stage", func(r *receipt, _ string) error { return validateDraft(r.Draft) }},
	"merge":        {"stage", func(r *receipt, _ string) error { return validateMerge(r.Merge) }},
	"release":      {"stage", func(r *receipt, _ string) error { return validateRelease(r.Release) }},
}

func loadReceipt(phase, evidence string, gate deliveryPhase) (*receipt, error) {
	current, err := decodeReceipt(evidence)
	if err != nil {
		return nil, fmt.Errorf("decode %s receipt: %w", phase, err)
	}
	if current.Phase != phase {
		return nil, fmt.Errorf("receipt phase %q does not match requested phase %q", current.Phase, phase)
	}
	if err := validateReceiptBody(current, phase, gate.scopeKind); err != nil {
		return nil, err
	}
	return current, nil
}
