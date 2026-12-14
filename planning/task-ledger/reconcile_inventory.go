package main

func approvalInventory(s snapshot, pin, revisedRoot string) (map[string]string, error) {
	approved := s
	if revisedRoot != "" {
		other, err := capture(revisedRoot)
		if err != nil {
			return nil, err
		}
		if other.Model != pin {
			if err := integratedSnapshot(other); err != nil {
				return nil, err
			}
		}
		approved = other
	}
	baseline := pin
	if revisedRoot != "" {
		pin = approved.Model
	}
	return approvalPins(approved, pin, baseline)
}
