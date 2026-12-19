package projectRecords

import (
	"os"
	"syscall"
)

// Only the platform scratch root may be shared, and the store itself must
// still have a separate, privately owned parent below that directory.
func safeManagedDirectory(name string) bool {
	info, err := os.Lstat(name)
	if err != nil || !info.IsDir() || !allowedManagedAncestor(name, info) {
		return false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != 0 && st.Uid != uint32(os.Geteuid()) {
		return false
	}
	if name == "/private/tmp" {
		return st.Uid == 0 && info.Mode()&os.ModeSticky != 0
	}
	return info.Mode().Perm()&0022 == 0
}
