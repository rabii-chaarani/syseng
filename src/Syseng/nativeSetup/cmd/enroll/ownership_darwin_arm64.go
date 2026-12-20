//go:build syseng_enrollment && cgo

package main

import (
	"os"
	"syscall"
)

func protected(p string, dir bool, mode os.FileMode) bool {
	f, err := os.Lstat(p)
	if err != nil || f.IsDir() != dir || (!dir && !f.Mode().IsRegular()) || f.Mode().Perm() != mode {
		return false
	}
	st, ok := f.Sys().(*syscall.Stat_t)
	return ok && st.Uid == 0 && st.Gid == 0 && (dir || st.Nlink == 1)
}
