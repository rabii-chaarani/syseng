//go:build syseng_enrollment && cgo

package main

import (
	"os"
)

func installed(role launchRole) bool {
	exe, err := os.Executable()
	if err != nil || exe != path(role) || os.Getppid() != 1 || os.Getuid() != uids[role] || os.Geteuid() != uids[role] {
		return false
	}
	for _, p := range []string{"/", "/private", "/private/var", "/private/var/db"} {
		if !protected(p, true, 0755) {
			return false
		}
	}
	return protected(root, true, 0700) && protected(exe, false, 0500)
}
