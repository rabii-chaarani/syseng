//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"crypto/ed25519"
	"errors"
	"net"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func n1SocketPair(t *testing.T) (*n1Wire, *n1Wire) {
	t.Helper()
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	t.Cleanup(cancel)
	endpoint := func(fd int) *n1Wire {
		file := os.NewFile(uintptr(fd), "test")
		c, err := net.FileConn(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		wire := &n1Wire{ctx: ctx, conn: c.(*net.UnixConn), current: func() bool { return true }}
		if err = wire.conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { wire.conn.Close() })
		return wire
	}
	return endpoint(fds[0]), endpoint(fds[1])
}

func TestN1StatusNeverIssuesChallenge(t *testing.T) {
	for _, which := range []string{"absent", "current", "revoked", "peer-changed", "unavailable"} {
		t.Run(which, func(t *testing.T) {
			client, server := n1SocketPair(t)
			receipt := [32]byte{2, 3}
			ctl := &n1Controller{}
			if which != "absent" {
				ctl.read = func(context.Context) ([32]byte, error) {
					if which == "peer-changed" {
						server.current = func() bool { return false }
					}
					if which == "revoked" {
						return receipt, errors.New("revoked")
					}
					if which == "unavailable" {
						return [32]byte{}, nil
					}
					return receipt, nil
				}
			}
			done := make(chan error, 1)
			go func() { defer server.conn.Close(); done <- ctl.handle(server) }()
			got, err := client.status()
			result := <-done
			if which == "current" {
				if err != nil || result != nil || got != receipt {
					t.Fatal("valid current receipt lost", err, result)
				}
			} else if err == nil || got != [32]byte{} {
				t.Fatal("read returned unverified state")
			}
		})
	}
}

func TestN1NoPermitNoPrompt(t *testing.T) {
	client, server := n1SocketPair(t)
	ctl := new(n1Controller)
	done := make(chan error, 1)
	go func() { defer server.conn.Close(); done <- ctl.handle(server) }()
	challenge, err := client.begin()
	if err == nil || challenge != [32]byte{} || <-done == nil {
		t.Fatal("ordinary startup enabled a challenge")
	}
}

func TestN1InvalidFrameAndPeerLoss(t *testing.T) {
	for _, which := range []string{"cancel", "disconnect", "substituted", "proof-first", "unknown", "extra"} {
		t.Run(which, func(t *testing.T) {
			client, server := n1SocketPair(t)
			read := false
			ctl := &n1Controller{read: func(context.Context) ([32]byte, error) { read = true; return [32]byte{1}, nil }}
			data := []byte{n1Status}
			switch which {
			case "cancel":
				ctx, stop := context.WithCancel(t.Context())
				stop()
				server.ctx = ctx
			case "disconnect":
				client.conn.Close()
			case "substituted":
				server.current = func() bool { return false }
			case "proof-first":
				data = append([]byte{n1Proof}, make([]byte, ed25519.PublicKeySize+ed25519.SignatureSize)...)
			case "unknown":
				data = []byte{255}
			case "extra":
				data = append(data, n1Status)
			}
			if which != "disconnect" {
				if _, err := client.conn.Write(data); err != nil {
					t.Fatal(err)
				}
			}
			if ctl.handle(server) == nil || read {
				t.Fatal("invalid frame reached authority")
			}
		})
	}
}
