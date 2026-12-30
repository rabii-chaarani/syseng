//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestN1TruncatedAndAncillaryFrames(t *testing.T) {
	for _, mode := range []string{"descriptor", "truncated", "timed-out", "invalid"} {
		t.Run(mode, func(t *testing.T) {
			client, server := n1SocketPair(t)
			switch mode {
			case "descriptor":
				f, err := os.Open(os.DevNull)
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
				if _, _, err = client.conn.WriteMsgUnix([]byte{n1Status}, unix.UnixRights(int(f.Fd())), nil); err != nil {
					t.Fatal(err)
				}
			case "truncated":
				if _, err := client.conn.Write([]byte{n1Challenge, 1}); err != nil {
					t.Fatal(err)
				}
				client.conn.CloseWrite()
			case "timed-out":
				if err := server.conn.SetReadDeadline(time.Now()); err != nil {
					t.Fatal(err)
				}
			case "invalid":
				expired, cancel := context.WithDeadline(server.ctx, time.Now().Add(-time.Second))
				defer cancel()
				server.ctx = expired
			}
			if _, _, err := server.receive(); err == nil {
				t.Fatal("invalid message accepted")
			}
		})
	}
}
