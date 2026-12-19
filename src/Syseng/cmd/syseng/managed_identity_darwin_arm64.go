package main

import (
	"os"
	"os/user"
)

// Only the installer-controlled system job can supply this identity.
// Parent PID is a precondition, never evidence of an admitted caller.
func serviceIdentity() bool {
	const service = "_syseng_test"
	if os.Getppid() != 1 || os.Getuid() != 461 || os.Geteuid() != 461 || os.Getgid() != 461 || os.Getegid() != 461 {
		return false
	}
	u, err := user.Lookup(service)
	if err != nil || u.Uid != "461" || u.Gid != "461" {
		return false
	}
	g, err := user.LookupGroup(service)
	return err == nil && g.Gid == "461"
}
