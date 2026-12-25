//go:build !darwin

package projectRecords

func reservedManagedStore(string) bool { return false }

func CheckOrdinaryStorePath(string) error { return nil }
