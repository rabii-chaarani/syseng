//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"net"
)

// The controller calls this only on its private enrolled socket. The caller
// owns the total lifetime; failure never falls back to another listener.
func (c *n1Controller) serve(ctx context.Context, conn *net.UnixConn) error {
	if conn == nil {
		return errN1Link
	}
	defer conn.Close()
	if c == nil || ctx == nil {
		return errN1Link
	}
	w, stop, err := openN1Wire(ctx, conn, true)
	if err != nil {
		return errN1Link
	}
	defer stop()
	if c.permit != nil {
		token, e := darwinUnixPeerToken(conn)
		if e != nil || !w.live() {
			return errN1Link
		}
		c.engineer = n1EngineerBinding(token)
	}
	return c.handle(w)
}

func openN1Wire(ctx context.Context, conn *net.UnixConn, server bool) (*n1Wire, func(), error) {
	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() != nil || conn.SetDeadline(deadline) != nil {
		return nil, nil, errN1Link
	}
	current, err := pinN1Peer(conn, server)
	if err != nil || current == nil || !current() {
		return nil, nil, errN1Link
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	return &n1Wire{ctx, conn, current}, func() { stop() }, nil
}

func dialN1(ctx context.Context) (*n1Wire, func(), error) {
	if ctx == nil || ctx.Err() != nil {
		return nil, nil, errN1Link
	}
	if _, ok := ctx.Deadline(); !ok {
		return nil, nil, errN1Link
	}
	var d net.Dialer
	c, err := d.DialContext(ctx, "unix", n1EnrollmentSocket)
	if err != nil {
		return nil, nil, errN1Link
	}
	conn := c.(*net.UnixConn)
	w, stop, err := openN1Wire(ctx, conn, false)
	if err != nil {
		conn.Close()
		return nil, nil, errN1Link
	}
	return w, func() { stop(); conn.Close() }, nil
}

// RequestN1Enrollment is available only from the installed engineer role.
// A returned receipt confirms enrollment, never an edit or review decision.
func RequestN1Enrollment(ctx context.Context, prompt N1ConsentPrompt) ([32]byte, error) {
	w, finish, err := dialN1(ctx)
	if err != nil {
		return [32]byte{}, errN1Link
	}
	defer finish()
	return w.authorize(prompt)
}

// ReadN1Enrollment never starts an enrollment exchange or invokes the UI.
func ReadN1Enrollment(ctx context.Context) ([32]byte, error) {
	w, finish, err := dialN1(ctx)
	if err != nil {
		return [32]byte{}, errN1Link
	}
	defer finish()
	return w.status()
}
