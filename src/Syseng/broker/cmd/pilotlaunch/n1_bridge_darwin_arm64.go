//go:build syseng_codebasegraph && cgo

package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

const n1BridgePath = n1Root + "/desktop/codex.sock"
const n1CodexPath = "/Applications/ChatGPT.app/Contents/Resources/codex-cli/CodexCLI.app/Contents/MacOS/codex"
const n1CodexHash = "714d76c7a517ce0059a9fe05e528fed90c25511a"

func n1CodexParent() (func() bool, error) {
	p, err := first.PilotProcessIdentity(os.Getppid(), 501, 20)
	if err != nil || p.Path != n1CodexPath || p.CodeHash != n1CodexHash {
		return nil, first.ErrUnverified
	}
	return func() bool {
		current, e := first.PilotProcessIdentity(os.Getppid(), 501, 20)
		return e == nil && current == p
	}, nil
}

func n1Bridge(ctx context.Context) error {
	parent, err := n1CodexParent()
	if err != nil {
		return err
	}
	var d net.Dialer
	raw, err := d.DialContext(ctx, "unix", n1BridgePath)
	if err != nil {
		return err
	}
	conn := raw.(*net.UnixConn)
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	if err = broker.CheckN1HostPeer(conn); err != nil {
		return err
	}
	var l pr.N1Launch
	if err = json.NewDecoder(conn).Decode(&l); err != nil {
		return first.ErrUnverified
	}
	peer, err := broker.PinN1Relay(conn, l, false)
	if err != nil || !parent() || !peer() {
		return first.ErrUnverified
	}
	if _, err = io.WriteString(conn, first.Digest(l.Spec.Bytes())); err != nil {
		return err
	}
	done := make(chan error, 2)
	go func() { _, e := io.Copy(conn, os.Stdin); done <- e }()
	go func() { _, e := io.Copy(os.Stdout, conn); done <- e }()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case err := <-done:
			return err
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if !parent() || !peer() {
				return first.ErrUnverified
			}
		}
	}
}

func n1AcceptBridge(ctx context.Context, l pr.N1Launch) (*net.UnixConn, error) {
	if err := broker.CheckN1DesktopDirectory(); err != nil {
		return nil, err
	}
	if _, err := os.Lstat(n1BridgePath); !os.IsNotExist(err) {
		return nil, first.ErrUnverified
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Net: "unix", Name: n1BridgePath})
	if err != nil {
		return nil, err
	}
	listener.SetUnlinkOnClose(false)
	defer listener.Close()
	if err = os.Chmod(n1BridgePath, 0600); err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { listener.Close() })
	defer stop()
	conn, err := listener.AcceptUnix()
	if err != nil {
		return nil, err
	}
	peer, err := broker.PinN1Relay(conn, l, true)
	if err != nil || !peer() {
		conn.Close()
		return nil, first.ErrUnverified
	}
	if deadline, ok := ctx.Deadline(); !ok || conn.SetDeadline(deadline) != nil {
		conn.Close()
		return nil, first.ErrUnverified
	}
	if err = json.NewEncoder(conn).Encode(l); err != nil {
		conn.Close()
		return nil, err
	}
	var ack [64]byte
	if _, err = io.ReadFull(conn, ack[:]); err != nil || string(ack[:]) != first.Digest(l.Spec.Bytes()) || !peer() {
		conn.Close()
		return nil, first.ErrUnverified
	}
	return conn, nil
}
