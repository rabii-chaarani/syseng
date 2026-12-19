package main

import (
	"os"
	"syscall"
)

const nativeRoot = "/private/var/db/syseng-native-test-407"
const nativeInstall = nativeRoot + "/deployment"
const nativeBroker = nativeInstall + "/bin/syseng"

// Require the installed file itself and every parent to have the exact
// owner, group and mode recorded by the installer.
func protectedObject(path string, group uint32, mode os.FileMode) bool {
	i, err := os.Lstat(path)
	if err != nil || i.Mode() != mode {
		return false
	}
	st, ok := i.Sys().(*syscall.Stat_t)
	return ok && st.Uid == 0 && st.Gid == group && (i.IsDir() || st.Nlink == 1)
}
