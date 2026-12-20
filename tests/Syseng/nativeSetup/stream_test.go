//go:build syseng_enrollment

package nativeSetup_test

import (
	"errors"
	e "github.com/rabii-chaarani/syseng/src/Syseng/nativeSetup/enrollment"
	"net"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestExchange(t *testing.T) {
	for _, kind := range []string{"success", "lost-ack", "changed-peer", "early-eof"} {
		t.Run(kind, func(t *testing.T) {
			f := makeTrial(t)
			server, client := net.Pipe()
			done := make(chan error, 1)
			deadline := time.Now().Add(2 * time.Second)
			go func() { done <- f.ctl.Exchange(server, e.Host, deadline, func() bool { return true }) }()
			if kind == "early-eof" {
				client.Close()
			} else {
				p := e.NewParticipant(f.roster, e.Host, key(3), func() time.Time { return f.now }, func(r e.Roster) bool { return r == f.roster })
				calls := 0
				err := p.Exchange(client, deadline, func() bool {
					calls++
					return !(kind == "lost-ack" && calls == 3 || kind == "changed-peer" && calls == 2)
				})
				if (err == nil) != (kind == "success") {
					t.Fatal("participant", err)
				}
			}
			err := <-done
			if (err == nil) != (kind == "success") {
				t.Fatal("controller", err)
			}
			if kind == "lost-ack" && !f.ctl.Spent(e.Host) {
				t.Fatal("refund after lost ack")
			}
			if kind != "success" {
				if _, err := f.ctl.Begin(e.Broker); err == nil {
					t.Fatal("cohort remained usable")
				}
			}
		})
	}
}

func TestUnixExchangeClosure(t *testing.T) {
	f := makeTrial(t)
	var common [32]byte
	for _, role := range []e.Role{e.Broker, e.Host, e.Dispatch} {
		pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
		if err != nil {
			t.Fatal(err)
		}
		wrap := func(fd int) net.Conn {
			file := os.NewFile(uintptr(fd), "test")
			c, err := net.FileConn(file)
			file.Close()
			if err != nil {
				t.Fatal(err)
			}
			return c
		}
		server, client := wrap(pair[0]), wrap(pair[1])
		p := e.NewParticipant(f.roster, role, key(byte(role)+1), func() time.Time { return f.now }, func(r e.Roster) bool { return r == f.roster })
		limit := time.Now().Add(2 * time.Second)
		done := make(chan error, 1)
		go func() { done <- f.ctl.Exchange(server, role, limit, func() bool { return true }) }()
		if err := p.Exchange(client, limit, func() bool { return true }); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		a, err := p.Observation()
		b, other := f.ctl.Observation(role)
		if err != nil || other != nil || a != b || a.Controller == a.Key {
			t.Fatal("receipt disagreement")
		}
		if common == [32]byte{} {
			common = a.Controller
		}
		if common != a.Controller {
			t.Fatal("different controllers")
		}
		for _, conn := range []net.Conn{client, server} {
			if _, err := conn.Write([]byte("x")); !errors.Is(err, net.ErrClosed) {
				t.Fatal("descriptor remained open", err)
			}
		}
	}
	if !f.ctl.Ready() {
		t.Fatal("incomplete cohort")
	}
}
