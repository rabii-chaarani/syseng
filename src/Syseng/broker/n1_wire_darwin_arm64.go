//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"crypto/ed25519"
	"errors"
	"net"

	"golang.org/x/sys/unix"
)

const (
	n1Status byte = iota + 1
	n1Enroll
	n1Challenge
	n1Proof
	n1Receipt
	n1Unavailable
	n1Received
	n1ProofSize = ed25519.PublicKeySize + ed25519.SignatureSize
)

var errN1Link = errors.New("private enrollment unavailable")

type n1Wire struct {
	ctx     context.Context
	conn    *net.UnixConn
	current func() bool
}

func (w *n1Wire) live() bool {
	return w.ctx.Err() == nil && w.current() && w.ctx.Err() == nil
}

// At each release point the peer owes no input. Extra data, closure or a
// replacement endpoint cannot advance the exchange.
func (w *n1Wire) idle() bool {
	if !w.live() {
		return false
	}
	raw, err := w.conn.SyscallConn()
	if err != nil {
		return false
	}
	ok := false
	err = raw.Control(func(fd uintptr) {
		n, e := unix.Poll([]unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}, 0)
		ok = e == nil && n == 0
	})
	return err == nil && ok
}

func (w *n1Wire) send(kind byte, payload []byte) error {
	if len(payload)+1 != n1Size(kind) || !w.idle() {
		return errN1Link
	}
	frame := append([]byte{kind}, payload...)
	n, err := w.conn.Write(frame)
	if err != nil || n != len(frame) {
		return errN1Link
	}
	return nil
}

func n1Size(kind byte) int {
	switch kind {
	case n1Status, n1Enroll, n1Unavailable, n1Received:
		return 1
	case n1Challenge, n1Receipt:
		return 33
	case n1Proof:
		return 1 + n1ProofSize
	}
	return -1
}

// The sender cannot choose a length. Reject descriptor-bearing messages,
// truncated writes and pipelined requests before consulting either owner.
func (w *n1Wire) receive() (byte, []byte, error) {
	buf := make([]byte, n1ProofSize+2)
	control := make([]byte, unix.Getpagesize())
	used := 0
	for w.live() {
		n, received, flags, _, err := w.conn.ReadMsgUnix(buf[used:], control)
		if received > 0 {
			discardN1Control(control[:received])
			break
		}
		if err != nil || n == 0 || flags&(unix.MSG_CTRUNC|unix.MSG_TRUNC) != 0 {
			break
		}
		used += n
		want := n1Size(buf[0])
		if used > want {
			break
		}
		if used == want && w.live() {
			return buf[0], buf[1:used], nil
		}
	}
	return 0, nil, errN1Link
}

func (w *n1Wire) expect(kind byte) ([]byte, error) {
	got, payload, err := w.receive()
	if err != nil || got != kind {
		return nil, errN1Link
	}
	return payload, nil
}
