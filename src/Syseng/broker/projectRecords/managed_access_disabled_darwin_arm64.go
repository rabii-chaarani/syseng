//go:build !cgo

package projectRecords

// Darwin ACLs must be checked before the managed profile may open stores.
func noManagedACL(string) bool { return false }

func noManagedGrant(string) bool { return false }

func controllerSearchOnly(string, int, string) bool { return false }
