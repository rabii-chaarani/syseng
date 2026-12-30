//go:build syseng_codebasegraph && !cgo

package projectRecords

// macOS peer identity and protected launch verification require cgo.
type n1LiveCommission struct{}

func (*n1LiveCommission) announce([32]byte) bool { return false }
