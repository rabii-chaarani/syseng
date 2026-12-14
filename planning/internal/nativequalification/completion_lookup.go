package nativequalification

// targetForReceipt resolves only the two task IDs that own captured receipts.
func targetForReceipt(taskID string) (Target, bool) {
	for _, target := range Targets {
		if target.Receipt == taskID {
			return target, true
		}
	}
	return Target{}, false
}

// targetForFull resolves a platform verification row that consumes a receipt.
func targetForFull(taskID string) (Target, bool) {
	for _, target := range Targets {
		if target.Full == taskID {
			return target, true
		}
	}
	return Target{}, false
}
