//go:build syseng_codebasegraph && cgo && !syseng_pilot

package main

import (
	"context"
	"net"
	"os"
	"os/exec"
	"syscall"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

const n1Rendezvous = n1Root + "/admin/start.sock"

func n1Environment() []string {
	return []string{
		"PATH=/usr/bin:/bin", "LC_ALL=C",
		"SYSENG_ENABLE_NATIVE_DESIGN=1", "SYSENG_ENABLE_GOVERNED_DRAFT=1", "SYSENG_ENABLE_ENGINEER_REVIEW=1", "SYSENG_ENABLE_MACOS_WORKER=1",
	}
}

func n1Child(role string, uid, gid uint32, files ...*os.File) (*exec.Cmd, error) {
	cmd := exec.Command(n1Root + "/" + role)
	cmd.Dir = "/private/var/empty"
	cmd.Env = n1Environment()
	cmd.ExtraFiles = files
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uid, Gid: gid, Groups: []uint32{}}}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}

func n1AdminPipe(ctx context.Context) (*os.File, error) {
	var d net.Dialer
	raw, err := d.DialContext(ctx, "unix", n1Rendezvous)
	if err != nil {
		return nil, err
	}
	defer raw.Close()
	c := raw.(*net.UnixConn)
	if err = pr.CheckN1Installer(c); err != nil {
		return nil, err
	}
	if !n1WaitBootstrap(ctx, c) || pr.CheckN1Installer(c) != nil {
		return nil, first.ErrUnverified
	}
	return c.File()
}

// launchd owns one job. Its original PID becomes the broker in place.
// The peers inherit separate private installer connections and the two
// ends of an SDK stream. No signing key crosses this bootstrap.
func runN1Bootstrap(ctx context.Context) error {
	if os.Geteuid() != 0 || os.Getegid() != 0 || os.Getppid() != 1 || broker.CheckN1Entry("bootstrap") != nil {
		return first.ErrUnverified
	}
	pair, err := socketPair()
	if err != nil {
		return err
	}
	defer closePair(pair)
	control, err := n1AdminPipe(ctx)
	if err != nil {
		return err
	}
	defer control.Close()
	for i, role := range []string{"adapter", "host"} {
		admin, err := n1AdminPipe(ctx)
		if err != nil {
			return err
		}
		child, err := n1Child(role, 501, 20, admin, pair[i])
		admin.Close()
		pair[i].Close()
		if err != nil {
			return err
		}
		defer func() {
			// Signal startup failure before waiting. Once unprivileged, launchd
			// retirement owns the other account's processes.
			control.Close()
			if os.Geteuid() == 0 {
				child.Process.Kill()
				child.Wait()
			} else {
				child.Process.Release()
			}
		}()
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = syscall.Setgroups([]int{}); err != nil {
		return err
	}
	if err = syscall.Setgid(461); err != nil {
		return err
	}
	if err = syscall.Setuid(461); err != nil {
		return err
	}
	if os.Getuid() != 461 || os.Getgid() != 461 || os.Geteuid() != 461 || os.Getegid() != 461 {
		return first.ErrUnverified
	}
	fd := int(control.Fd())
	if fd != 3 {
		if err = syscall.Dup2(fd, 3); err != nil {
			return err
		}
	}
	defer syscall.Close(3)
	if _, _, e := syscall.Syscall(syscall.SYS_FCNTL, 3, syscall.F_SETFD, 0); e != 0 {
		return e
	}
	const path = n1Root + "/broker"
	return syscall.Exec(path, []string{path}, n1Environment())
}
