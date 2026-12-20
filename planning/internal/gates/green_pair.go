package gates

import "fmt"

func validatePairedGreen(current *receipt, redEvidence string) error {
	prior, err := loadPairedRed(redEvidence)
	if err != nil {
		return err
	}
	if err := validateGreen(current.Green); err != nil {
		return err
	}
	return validatePair(current, prior)
}

func loadPairedRed(redEvidence string) (*receipt, error) {
	prior, err := decodeReceipt(redEvidence)
	if err != nil {
		return nil, fmt.Errorf("decode paired Red receipt: %w", err)
	}
	if prior.Phase != "red" {
		return nil, fmt.Errorf("paired receipt phase must be red, got %q", prior.Phase)
	}
	if err := validateReceiptBody(prior, "red", "task"); err != nil {
		return nil, fmt.Errorf("paired Red receipt: %w", err)
	}
	if err := validateRed(prior.Red); err != nil {
		return nil, fmt.Errorf("paired Red receipt: %w", err)
	}
	return prior, nil
}
