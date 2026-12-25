//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"net"
	"os"

	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

// ServeN1Enrollment is for the directly launched controller only. An
// inherited install handoff is required even when the files already exist.
func ServeN1Enrollment(ctx context.Context, listener *net.UnixListener) error {
	if !n1ListenerReady(ctx, listener) {
		return errN1Link
	}
	permit, err := pr.AcceptN1Commission(ctx)
	if err != nil {
		return errN1Link
	}
	defer permit.Close()
	controller := n1Controller{permit: permit, read: pr.CurrentN1Receipt, publish: permit.Publish}
	if err := controller.accept(ctx, listener); err != nil {
		return err
	}
	return permit.ConfirmLaunch(controller.engineer)
}

// ServeN1Readback is a distinct operation. It never opens the controller's
// private key, issues a challenge or creates a replacement installation.
func ServeN1Readback(ctx context.Context, listener *net.UnixListener) error {
	if !n1ListenerReady(ctx, listener) {
		return errN1Link
	}
	controller := n1Controller{read: pr.CurrentN1Receipt}
	return controller.accept(ctx, listener)
}

func n1ListenerReady(ctx context.Context, listener *net.UnixListener) bool {
	if listener == nil || ctx == nil || ctx.Err() != nil || listener.Addr().String() != n1EnrollmentSocket {
		return false
	}
	deadline, ok := ctx.Deadline()
	return ok && os.Geteuid() == 462 && os.Getegid() == 462 && n1CheckInstall() == nil && listener.SetDeadline(deadline) == nil
}

func (c *n1Controller) accept(ctx context.Context, listener *net.UnixListener) error {
	stop := context.AfterFunc(ctx, func() { listener.Close() })
	defer stop()
	conn, err := listener.AcceptUnix()
	if err != nil {
		return errN1Link
	}
	return c.serve(ctx, conn)
}
