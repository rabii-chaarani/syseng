//go:build cgo

package firstneeds

/*
#cgo LDFLAGS: -framework Security -framework Foundation
#include "mach.h"
*/
import "C"
import (
	"encoding/hex"
	"unsafe"
)

func (w *machWire) live() bool { return w.port != nil && C.lane_live(w.port) != 0 }
func brokerImage() string {
	var b [20]byte
	if C.lane_image(unsafe.Pointer(&b[0])) == 0 {
		return ""
	}
	return hex.EncodeToString(b[:])
}

func (w *machWire) close() {
	if w.port != nil {
		C.lane_close(w.port)
		w.port = nil
		clear(w.pin.Secret[:])
	}
}
