//go:build syseng_enrollment && cgo

package main

import (
	"os"
	"syscall"
)

func node(r launchRoster, i launchRole) bool {
	fi, err := os.Lstat(path(i) + ".sock")
	if err != nil || fi.Mode()&os.ModeSocket == 0 || fi.Mode().Perm() != 0600 {
		return false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Uid == 0 && st.Nlink == 1 && r.Nodes[i-1] == [2]uint64{uint64(st.Dev), st.Ino}
}
