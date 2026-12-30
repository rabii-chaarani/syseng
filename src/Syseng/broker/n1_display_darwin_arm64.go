//go:build syseng_codebasegraph && cgo

package broker

import (
	"os"
	"syscall"
)

// N1PrivateDisplay checks the dedicated search-only grant without exposing
// a caller-selected path or making the patch world-traversable.
func N1PrivateDisplay() bool {
	const name = n1InstallRoot + "/private"
	info, err := os.Lstat(name)
	if err != nil || info.Mode() != os.ModeDir|0700 {
		return false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && st.Uid == 0 && st.Gid == 0 && n1ExactACL(name, true)
}
