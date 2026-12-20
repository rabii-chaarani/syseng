//go:build syseng_enrollment && cgo

package main

import (
	"syscall"
	"unsafe"
)

// The kernel spelling is opaque. It is never used to select a path.
func kernelName(fd uintptr, remote bool) (string, error) {
	var a syscall.RawSockaddrUnix
	n := uint32(unsafe.Sizeof(a))
	call := uintptr(syscall.SYS_GETSOCKNAME)
	if remote {
		call = syscall.SYS_GETPEERNAME
	}
	_, _, err := syscall.Syscall(call, fd, uintptr(unsafe.Pointer(&a)), uintptr(unsafe.Pointer(&n)))
	if err != 0 || a.Family != syscall.AF_UNIX || n != uint32(a.Len) || n <= 2 || n > uint32(unsafe.Sizeof(a)) {
		return "", errRefused
	}
	b := unsafe.Slice((*byte)(unsafe.Pointer(&a.Path[0])), int(n)-2)
	return pathname(b, len(a.Path))
}
