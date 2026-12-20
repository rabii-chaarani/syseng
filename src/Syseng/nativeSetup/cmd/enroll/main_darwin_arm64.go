//go:build syseng_enrollment && cgo

// Command enroll is a default-off installer qualification entry. It neither
// opens the project stores nor supplies an authority to the business lanes.
package main

import (
	"os"
)

const root = "/private/var/db/syseng-407-enroll"

var installedRole string // fixed by the reviewed build, never from arguments
var names = [4]string{"control", "broker", "host", "dispatch"}
var uids = [4]int{462, 461, 501, 501}

func path(role launchRole) string { return root + "/" + names[role] }

func main() {
	if len(os.Args) == 1 {
		for i, name := range names {
			if installedRole == name {
				err := run(launchRole(i))
				if err == nil {
					return
				}
				if code, ok := err.(setupFailure); ok {
					os.Exit(int(code))
				}
				break
			}
		}
	}
	os.Exit(77)
}
