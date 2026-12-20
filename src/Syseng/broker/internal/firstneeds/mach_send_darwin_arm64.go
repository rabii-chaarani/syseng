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

func (w *machWire) send(kind byte, payload []byte) error {
	packet := append(w.mac(kind, payload), payload...)
	if w.port == nil || C.lane_send(w.port, unsafe.Pointer(&packet[0]), C.size_t(len(packet))) == 0 {
		return ErrUnverified
	}
	w.counter++
	return nil
}
