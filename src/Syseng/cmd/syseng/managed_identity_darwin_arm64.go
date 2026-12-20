package main

import (
	"os"
	"os/user"
	"strconv"
)

// These checks guard an inactive service entry, never a project grant.
// Parent PID is a precondition, never evidence of an admitted caller.
func serviceIdentity(service string, uid int) bool {
	expected := strconv.Itoa(uid)
	if os.Getppid() != 1 || os.Getuid() != uid || os.Geteuid() != uid || os.Getgid() != uid || os.Getegid() != uid {
		return false
	}
	u, err := user.Lookup(service)
	if err != nil || u.Uid != expected || u.Gid != expected {
		return false
	}
	g, err := user.LookupGroup(service)
	return err == nil && g.Gid == expected
}
