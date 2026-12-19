package main

import "os"

func installedBroker() bool {
	path, err := nativeExecutable()
	if err != nil || path != nativeBroker {
		return false
	}
	for _, d := range []string{"/", "/private", "/private/var", "/private/var/db"} {
		if !protectedObject(d, 0, os.ModeDir|0755) {
			return false
		}
	}
	for _, d := range []string{nativeRoot, nativeInstall, nativeInstall + "/bin"} {
		if !protectedObject(d, 461, os.ModeDir|0710) {
			return false
		}
	}
	return verifyServiceImage()
}
