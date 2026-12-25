//go:build syseng_codebasegraph && cgo

package main

import (
	"context"
	"crypto/ed25519"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"os"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	"golang.org/x/sys/unix"
)

type n1ClientTicket struct {
	Launch pr.N1Launch
	Secret [32]byte
	Renew  bool
}

func n1FileConn(ctx context.Context, fd int) (*net.UnixConn, error) {
	unix.CloseOnExec(fd)
	file := os.NewFile(uintptr(fd), "role")
	if file == nil {
		return nil, first.ErrUnverified
	}
	raw, err := net.FileConn(file)
	file.Close()
	if err != nil {
		return nil, err
	}
	c, ok := raw.(*net.UnixConn)
	deadline, bounded := ctx.Deadline()
	if !ok || !bounded || c.SetDeadline(deadline) != nil {
		raw.Close()
		return nil, first.ErrUnverified
	}
	context.AfterFunc(ctx, func() { c.Close() })
	return c, nil
}

// Each child creates its key after the privilege drop. Only the public
// half crosses the original root handoff.
func n1Participant(ctx context.Context, role string) error {
	admin, err := n1FileConn(ctx, 3)
	if err != nil {
		return err
	}
	defer admin.Close()
	if err = pr.CheckN1Installer(admin); err != nil {
		return err
	}
	public, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		return err
	}
	defer clear(key)
	pin := pr.N1RolePin{PID: uint32(os.Getpid()), Key: [32]byte(public)}
	var review *net.UnixListener
	restart, err := pr.N1RestartMode()
	if err != nil {
		return err
	}
	if role == "broker" && !restart {
		review, err = broker.ListenN1(true)
		if err != nil {
			return err
		}
		defer review.Close()
	}
	if err = binary.Write(admin, binary.BigEndian, pin); err != nil {
		return err
	}
	decoder := json.NewDecoder(admin)
	decoder.DisallowUnknownFields()
	if role == "broker" {
		var ticket broker.N1BrokerTicket
		defer clear(ticket.Secrets[:])
		if err = decoder.Decode(&ticket); err != nil || ticket.Launch.Restart != restart || pr.CheckN1Installer(admin) != nil {
			return first.ErrUnverified
		}
		// Keep the following binary challenge separate from buffered JSON.
		if _, err = admin.Write([]byte{1}); err != nil {
			return err
		}
		return broker.RunN1Broker(ctx, ticket, key, admin, review)
	}
	var ticket n1ClientTicket
	defer clear(ticket.Secret[:])
	if err = decoder.Decode(&ticket); err != nil || pr.CheckN1Installer(admin) != nil {
		return first.ErrUnverified
	}
	if ticket.Renew != restart || ticket.Launch.Restart != restart {
		return first.ErrUnverified
	}
	if restart {
		index := 0
		if role == "host" {
			index = 1
		}
		client, e := n1ConnectRole(ctx, ticket.Launch, index, ticket.Secret, key, true)
		if e != nil {
			return e
		}
		defer client.Close()
		return n1WaitInstaller(admin)
	}
	return runN1Client(ctx, role, key, ticket)
}

func runN1Client(ctx context.Context, role string, key ed25519.PrivateKey, t n1ClientTicket) error {
	stream, err := n1FileConn(ctx, 4)
	if err != nil {
		return err
	}
	defer stream.Close()
	i := 0
	if role == "host" {
		i = 1
	} else if role != "adapter" {
		return first.ErrUnverified
	}
	client, err := n1ConnectRole(ctx, t.Launch, i, t.Secret, key, t.Renew)
	if err != nil {
		return err
	}
	defer client.Close()
	if role == "adapter" {
		return n1ServeAdapter(ctx, stream, client, t.Launch.Spec)
	}
	bridge, err := n1AcceptBridge(ctx, t.Launch)
	if err != nil {
		return err
	}
	defer bridge.Close()
	return n1ServeHost(ctx, bridge, stream, client, t.Launch.Spec)
}

// Keep both role connections open through the broker's sealed check.
// Restart never reads the MCP stream or opens a bridge.
func n1WaitInstaller(c *net.UnixConn) error {
	var extra [1]byte
	if n, err := c.Read(extra[:]); n != 0 || err != io.EOF {
		return first.ErrUnverified
	}
	return nil
}
