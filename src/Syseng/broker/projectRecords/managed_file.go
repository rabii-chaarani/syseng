//go:build darwin && arm64

package projectRecords

import (
	"os"
	"syscall"
)

func privatePath(name string, directory bool) error {
	info, err := os.Lstat(name)
	if err != nil {
		return err
	}
	if info.Mode().Perm()&0077 != 0 || info.IsDir() != directory || !noManagedGrant(name) {
		return errInstallation
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Geteuid()) {
		return errInstallation
	}
	if !directory && (!info.Mode().IsRegular() || stat.Nlink != 1) {
		return errInstallation
	}
	return nil
}
