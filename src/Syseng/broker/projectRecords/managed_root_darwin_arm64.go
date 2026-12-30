package projectRecords

import (
	"os"
	"syscall"
)

// Only the installed root permits the issuer's exact non-inherited
// traversal grant. File and data directory ACL policy remains unchanged.
func allowedManagedAncestor(path string, info os.FileInfo) bool {
	const fixedRoot = "/private/var/db/syseng-native-test-407"
	if path == pilotRoot {
		st, ok := info.Sys().(*syscall.Stat_t)
		return codebaseGraphBuild && os.Geteuid() == 461 && os.Getegid() == 461 && ok &&
			st.Uid == 0 && st.Gid == 461 && info.Mode() == os.ModeDir|0710 && noManagedACL(path)
	}
	if path != fixedRoot {
		return noManagedGrant(path)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	return os.Geteuid() == 461 && os.Getegid() == 461 && ok && st.Uid == 0 && st.Gid == 461 && info.Mode() == os.ModeDir|0710 &&
		controllerSearchOnly(path, 462, "6B0129B9-E041-4D3F-A8CA-AA0F76A4D485")
}
