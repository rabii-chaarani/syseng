package main

import "os"

func installedService(executable string, group uint32, dirs ...string) bool {
	path, err := nativeExecutable()
	if err != nil || path != executable {
		return false
	}
	for _, d := range []string{"/", "/private", "/private/var", "/private/var/db"} {
		if !protectedObject(d, 0, os.ModeDir|0755) {
			return false
		}
	}
	if !protectedObject(nativeRoot, 461, os.ModeDir|0710) {
		return false
	}
	for _, d := range dirs {
		if !protectedObject(d, group, os.ModeDir|0710) {
			return false
		}
	}
	return verifyServiceImage(path, group)
}
