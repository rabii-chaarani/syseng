//go:build syseng_codebasegraph && cgo && !syseng_pilot

package main

import (
	"context"
	"encoding/binary"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	"golang.org/x/sys/unix"
)

func TestN1InheritedRole(t *testing.T) {
	step := os.Getenv("SYSENG_TEST_N1_FD")
	if step == "" {
		return
	}
	if step != "bootstrap" {
		pipe := os.NewFile(3, "role")
		pin := pr.N1RolePin{PID: uint32(os.Getpid()), Key: [32]byte{step[0]}}
		if os.Getenv("SYSENG_TEST_N1_CASE") == "wrong-pin" && step == "host" {
			pin.PID++
		}
		if os.Getenv("SYSENG_TEST_N1_CASE") == "duplicate-key" && step == "host" {
			pin.Key[0] = 'a'
		}
		if binary.Write(pipe, binary.BigEndian, pin) != nil {
			os.Exit(1)
		}
		var done [1]byte
		pipe.Read(done[:])
		return
	}
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	var pipes [3]*os.File
	for i := range pipes {
		conn, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: os.Getenv("SYSENG_TEST_N1_PATH"), Net: "unix"})
		if err != nil || !n1WaitBootstrap(ctx, conn) {
			os.Exit(2)
		}
		pipes[i], err = conn.File()
		conn.Close()
		if err != nil {
			os.Exit(3)
		}
	}
	for i, role := range []string{"adapter", "host"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestN1InheritedRole$")
		cmd.Env = append(os.Environ(), "SYSENG_TEST_N1_FD="+role)
		cmd.ExtraFiles = []*os.File{pipes[i+1]}
		if cmd.Start() != nil {
			os.Exit(4)
		}
		pipes[i+1].Close()
	}
	if syscall.Dup2(int(pipes[0].Fd()), 3) != nil {
		os.Exit(5)
	}
	os.Setenv("SYSENG_TEST_N1_FD", "broker")
	if syscall.Exec(os.Args[0], []string{os.Args[0], "-test.run=^TestN1InheritedRole$"}, os.Environ()) != nil {
		os.Exit(6)
	}
}

func TestN1InheritedStartup(t *testing.T) {
	for _, mode := range []string{"current", "wrong-pin", "duplicate-key", "changed-job", "wrong-writer", "changed-lifetime", "dropped"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			path := filepath.Join(t.TempDir(), "s")
			listener, e := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
			if e != nil {
				t.Fatal(e)
			}
			defer listener.Close()
			d, _ := ctx.Deadline()
			listener.SetDeadline(d)
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestN1InheritedRole$")
			cmd.Env = append(os.Environ(), "SYSENG_TEST_N1_FD=bootstrap", "SYSENG_TEST_N1_PATH="+path, "SYSENG_TEST_N1_CASE="+mode)
			if e = cmd.Start(); e != nil {
				t.Fatal(e)
			}
			defer func() {
				if err := cmd.Wait(); err != nil && mode == "current" {
					t.Error(err)
				}
			}()
			var roles n1Participants
			defer roles.close()
			seen := 0
			observe := func(c *net.UnixConn, name string, job int) (first.PilotProcess, error) {
				raw, e := c.SyscallConn()
				if e != nil {
					return first.PilotProcess{}, e
				}
				var pid int
				if err := raw.Control(func(fd uintptr) { pid, e = unix.GetsockoptInt(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERPID) }); err != nil || e != nil {
					return first.PilotProcess{}, first.ErrUnverified
				}
				if name == "bootstrap" {
					seen++
				} else if seen != 3 {
					t.Fatal("read a pin before three acknowledgements")
				}
				if job != 0 && job != cmd.Process.Pid {
					t.Fatal("wrong launchd identity")
				}
				if mode == "changed-job" && seen == 2 {
					return first.PilotProcess{}, first.ErrUnverified
				}
				p, e := first.PilotProcessIdentity(pid, os.Geteuid(), os.Getegid())
				if mode == "wrong-writer" && name == "adapter" {
					p.PID = cmd.Process.Pid
				}
				if mode == "changed-lifetime" && name == "broker" {
					p.Lifetime++
				}
				if mode == "dropped" && name == "host" {
					c.Close()
				}
				return p, e
			}
			pins, err := roles.receive(ctx, listener, observe)
			if (err == nil) != (mode == "current") {
				t.Fatalf("handoff %v, accepted %d connections", err, seen)
			}
			if err == nil && (int(pins.Broker.PID) != cmd.Process.Pid || pins.Host.Key[0] != 'h' || pins.Adapter.Key[0] != 'a') {
				t.Fatal("role binding")
			}
		})
	}
}

func TestN1BootstrapDenial(t *testing.T) {
	for _, mode := range []string{"tampered", "lost", "timeout", "cancelled"} {
		t.Run(mode, func(t *testing.T) {
			f, e := socketPair()
			if e != nil {
				t.Fatal(e)
			}
			defer closePair(f)
			raw, e := net.FileConn(f[0])
			if e != nil {
				t.Fatal(e)
			}
			defer raw.Close()
			ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
			defer cancel()
			switch mode {
			case "lost":
				f[1].Close()
			case "tampered":
				f[1].Write([]byte{0})
			case "cancelled":
				cancel()
			}
			if n1WaitBootstrap(ctx, raw.(*net.UnixConn)) {
				t.Fatal("continued without confirmation")
			}
		})
	}
}
