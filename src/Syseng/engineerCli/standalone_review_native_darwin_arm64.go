//go:build darwin && arm64 && cgo

package engineerCli

/*
#cgo CFLAGS: -fblocks -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework LocalAuthentication -framework Security -framework CoreGraphics
#include <stdlib.h>
int standalone_open_workspace(const char *link);
int standalone_signed_self(void);
int standalone_signed_path(const char *path);
int standalone_signed_pid(int pid, const char *path);
int standalone_console_session(void);
int standalone_peer_pid(int fd);
int standalone_connection_open(int fd);
int standalone_review_prompt(const char *presentation, int fd, int mode);
*/
import "C"

import (
	"net"
	"unsafe"
)

func standaloneNativeSignedSelf() bool { return C.standalone_signed_self() == 1 }

func standaloneNativeSignedPath(path string) bool {
	value := C.CString(path)
	defer C.free(unsafe.Pointer(value))
	return C.standalone_signed_path(value) == 1
}

func standaloneNativeSignedPID(pid int, path string) bool {
	value := C.CString(path)
	defer C.free(unsafe.Pointer(value))
	return C.standalone_signed_pid(C.int(pid), value) == 1
}

func standaloneNativeConsoleSession() bool { return C.standalone_console_session() == 1 }

func standaloneNativePeerPID(conn net.Conn) int {
	unixConn, ok := conn.(*net.UnixConn)
	if !ok {
		return -1
	}
	raw, err := unixConn.SyscallConn()
	if err != nil {
		return -1
	}
	pid := -1
	if err := raw.Control(func(fd uintptr) { pid = int(C.standalone_peer_pid(C.int(fd))) }); err != nil {
		return -1
	}
	return pid
}

func standaloneNativeConnectionOpen(conn net.Conn) bool {
	unixConn, ok := conn.(*net.UnixConn)
	if !ok {
		return false
	}
	raw, err := unixConn.SyscallConn()
	if err != nil {
		return false
	}
	open := false
	if err := raw.Control(func(fd uintptr) { open = C.standalone_connection_open(C.int(fd)) == 1 }); err != nil {
		return false
	}
	return open
}

func standaloneNativePrompt(presentation string, conn net.Conn, mode int) int {
	unixConn, ok := conn.(*net.UnixConn)
	if !ok {
		return -1
	}
	raw, err := unixConn.SyscallConn()
	if err != nil {
		return -1
	}
	text := C.CString(presentation)
	defer C.free(unsafe.Pointer(text))
	status := -1
	if err := raw.Control(func(fd uintptr) { status = int(C.standalone_review_prompt(text, C.int(fd), C.int(mode))) }); err != nil {
		return -1
	}
	return status
}

func OpenWorkspaceLink(link string) bool {
	value := C.CString(link)
	defer C.free(unsafe.Pointer(value))
	return C.standalone_open_workspace(value) == 1
}

func WorkspaceConsole() bool { return standaloneNativeConsoleSession() && standaloneNativeSignedSelf() }
