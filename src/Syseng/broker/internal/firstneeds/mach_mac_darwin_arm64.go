//go:build cgo

package firstneeds

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
)

func (w *machWire) mac(kind byte, payload []byte) []byte {
	h := hmac.New(sha256.New, w.pin.Secret[:])
	h.Write([]byte(w.domain))
	h.Write([]byte{0, kind})
	h.Write(binary.BigEndian.AppendUint64(nil, w.counter))
	h.Write(payload)
	return h.Sum(nil)
}

// The alternating protocol fixes direction and type at each sequence number.
const (
	roleHello byte = iota + 1
	brokerHello
	brokerChallenge
	roleSignature
)
