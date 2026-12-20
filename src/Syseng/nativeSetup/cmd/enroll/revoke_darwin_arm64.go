//go:build syseng_enrollment && cgo

package main

import (
	"os"
	"syscall"
)

func revoked(i launchRole) bool {
	fi, err := os.Lstat(path(i) + ".sock")
	if err != nil || fi.Mode()&os.ModeSocket == 0 || fi.Mode().Perm() != 0600 {
		return false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != 0 || st.Nlink != 1 || syscall.Access(path(i)+".sock", 2) != syscall.EACCES {
		return false
	}
	return true
}
