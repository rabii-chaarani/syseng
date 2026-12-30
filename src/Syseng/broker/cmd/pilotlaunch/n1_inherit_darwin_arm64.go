//go:build syseng_codebasegraph && cgo && !syseng_pilot

package main

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	"golang.org/x/sys/unix"
)

const n1BootstrapAccepted byte = 1

var errN1Bootstrap = errors.New("unverified bootstrap")

type n1ObservePeer func(*net.UnixConn, string, int) (first.PilotProcess, error)

func n1WaitBootstrap(ctx context.Context, c *net.UnixConn) bool {
	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() != nil || c.SetReadDeadline(deadline) != nil {
		return false
	}
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	var ack [1]byte
	_, err := io.ReadFull(c, ack[:])
	return err == nil && ack[0] == n1BootstrapAccepted && ctx.Err() == nil
}

func (roles *n1Participants) close() {
	for _, c := range roles {
		if c != nil {
			c.Close()
		}
	}
}

// Acknowledge each root connection before it can be inherited. Waiting
// for a broker pin here would block the shim before its final exec.
func (roles *n1Participants) receive(ctx context.Context, l *net.UnixListener, observe n1ObservePeer) (pr.N1RoleSet, error) {
	var shim first.PilotProcess
	var empty pr.N1RoleSet
	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() != nil {
		return empty, errN1Bootstrap
	}
	for i := range roles {
		c, err := l.AcceptUnix()
		if err != nil {
			return empty, errN1Bootstrap
		}
		roles[i] = c
		context.AfterFunc(ctx, func() { c.Close() })
		if c.SetDeadline(deadline) != nil {
			return empty, errN1Bootstrap
		}
		p, e := observe(c, "bootstrap", shim.PID)
		if e != nil || p.PID <= 1 || p.Lifetime == 0 || i > 0 && p != shim {
			return empty, errN1Bootstrap
		}
		shim = p
		if n, e := c.Write([]byte{n1BootstrapAccepted}); e != nil || n != 1 {
			return empty, errN1Bootstrap
		}
	}
	return roles.pins(shim, observe)
}

func (roles n1Participants) pins(shim first.PilotProcess, observe n1ObservePeer) (pr.N1RoleSet, error) {
	var out, empty pr.N1RoleSet
	names := [3]string{"broker", "adapter", "host"}
	var writers [3]first.PilotProcess
	seen := map[[32]byte]bool{{}: true}
	for i, pin := range []*pr.N1RolePin{&out.Broker, &out.Adapter, &out.Host} {
		if binary.Read(roles[i], binary.BigEndian, pin) != nil || seen[pin.Key] {
			return empty, first.ErrUnverified
		}
		seen[pin.Key] = true
		p, e := observe(roles[i], names[i], shim.PID)
		if e != nil || p.PID <= 1 || p.PID != int(pin.PID) || p.Lifetime == 0 {
			return empty, first.ErrUnverified
		}
		if i == 0 && (p.PID != shim.PID || p.Lifetime != shim.Lifetime) {
			return empty, first.ErrUnverified
		}
		writers[i] = p
	}
	if out.Broker.PID == out.Host.PID || out.Broker.PID == out.Adapter.PID || out.Adapter.PID == out.Host.PID {
		return empty, first.ErrUnverified
	}
	for i, c := range roles {
		p, e := observe(c, names[i], shim.PID)
		if e != nil || p != writers[i] || !n1IdlePipe(c) {
			return empty, first.ErrUnverified
		}
	}
	return out, nil
}

// After its single role pin each peer must be connected and waiting.
func n1IdlePipe(c *net.UnixConn) bool {
	raw, e := c.SyscallConn()
	if e != nil {
		return false
	}
	idle := false
	e = raw.Control(func(fd uintptr) {
		p := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		n, err := unix.Poll(p, 0)
		idle = err == nil && n == 0
	})
	return e == nil && idle
}
