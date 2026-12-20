//go:build cgo

package firstneeds

/*
#cgo LDFLAGS: -framework Security -framework Foundation
#include "mach.h"
*/
import "C"
import (
	"unsafe"
)

type machWire struct {
	pin     MachPin
	port    C.mach_lane
	stamp   uint64
	domain  string
	counter uint64
}

// openWire pins the peer before activation. Both sides derive the same
// authentication domain without sending installation details in a hello.
func openWire(p MachPin, installation, channel string, server bool) (*machWire, error) {
	if !p.valid() {
		return nil, ErrUnverified
	}
	name := C.CString(p.Service)
	defer C.free(unsafe.Pointer(name))
	rule := C.CString(`cdhash H"` + p.Hash + `"`)
	defer C.free(unsafe.Pointer(rule))
	var listen C.int
	if server {
		listen = 1
	}
	port := C.lane_open(name, rule, C.int(p.PID), C.int(p.UID), listen)
	if port == nil {
		return nil, ErrUnverified
	}
	return &machWire{pin: p, port: port, stamp: uint64(C.lane_stamp(port)), domain: "syseng/mach/1/" + Digest([]byte(installation)) + "/" + channel + "/" + p.Service}, nil
}
