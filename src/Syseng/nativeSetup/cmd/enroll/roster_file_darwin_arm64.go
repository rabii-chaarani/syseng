//go:build syseng_enrollment && cgo

package main

import (
	"os"
	"syscall"
)

func rosterFile(f *os.File, size int) bool {
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm() != 0444 || fi.Size() != int64(size) {
		return false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Nlink == 1 && st.Uid == 0 && st.Gid == 0
}
