//go:build syseng_codebasegraph && cgo && !syseng_pilot

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

// Pins are baked into the individually reviewed installer image.
var n1JobDigest, n1InvocationDuration string

func n1Tickets(pins pr.N1RoleSet, l pr.N1Launch, c pr.N1Candidate, inventory []byte, timeout time.Duration) (broker.N1BrokerTicket, [2]n1ClientTicket, error) {
	var empty broker.N1BrokerTicket
	var clients [2]n1ClientTicket
	if timeout <= 0 || len(inventory) == 0 || len(c.Package) == 0 || l.Broker.PID != int(pins.Broker.PID) || !bytes.Equal(l.BrokerKey, pins.Broker.Key[:]) {
		return empty, clients, first.ErrUnverified
	}
	b := broker.N1BrokerTicket{Launch: l, Candidate: c, Inventory: inventory, InvocationTimeout: timeout}
	for i, r := range []pr.N1RolePin{pins.Adapter, pins.Host} {
		if int(r.PID) != [2]int{l.Adapter.PID, l.Host.PID}[i] || !bytes.Equal(r.Key[:], l.Spec.Roles[i].Public) {
			return empty, [2]n1ClientTicket{}, first.ErrUnverified
		}
		if _, err := rand.Read(b.Secrets[i][:]); err != nil || b.Secrets[i] == [32]byte{} || b.Secrets[0] == b.Secrets[1] {
			return empty, [2]n1ClientTicket{}, first.ErrUnverified
		}
		clients[i] = n1ClientTicket{Launch: l, Renew: l.Restart, Secret: b.Secrets[i]}
	}
	return b, clients, nil
}

type n1Participants [3]*net.UnixConn

func (roles n1Participants) distribute(ctx context.Context, g *pr.N1InstallGrant, pins pr.N1RoleSet, timeout time.Duration) error {
	l, c, err := g.BindRoles(ctx, roles[0], pins)
	if err != nil {
		return err
	}
	inventory, err := g.Inventory()
	if err != nil {
		return err
	}
	b, clients, err := n1Tickets(pins, l, c, inventory, timeout)
	if err != nil {
		return err
	}
	defer clear(b.Secrets[:])
	defer clear(clients[:])
	if err = json.NewEncoder(roles[0]).Encode(b); err != nil {
		return err
	}
	var ready [1]byte
	if _, err = io.ReadFull(roles[0], ready[:]); err != nil || ready[0] != 1 {
		return first.ErrUnverified
	}
	for i := range clients {
		if err = json.NewEncoder(roles[i+1]).Encode(clients[i]); err != nil {
			return err
		}
	}
	if l.Restart {
		return g.FinishRenewal(ctx, roles[0])
	}
	return g.Authorize(ctx, roles[0])
}

func n1LaunchControl(ctx context.Context, action, target string) error {
	cmd := exec.CommandContext(ctx, "/bin/launchctl", action, "system", target)
	cmd.Dir = "/private/var/empty"
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}
	return cmd.Run()
}

func runN1Installer(ctx context.Context) (result error) {
	if os.Geteuid() != 0 || os.Getegid() != 0 || broker.CheckN1Entry("installer") != nil {
		return first.ErrUnverified
	}
	deadline, ok := ctx.Deadline()
	timeout, err := time.ParseDuration(n1InvocationDuration)
	if !ok || err != nil || timeout <= 0 || ctx.Err() != nil || pr.CheckN1Setup(n1JobDigest) != nil {
		return first.ErrUnverified
	}
	restart, e := pr.N1RestartMode()
	if e != nil {
		return e
	}
	if _, err = os.Lstat(n1Rendezvous); !os.IsNotExist(err) {
		return first.ErrUnverified
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Net: "unix", Name: n1Rendezvous})
	if err != nil {
		return err
	}
	defer listener.Close()
	if listener.SetDeadline(deadline) != nil || os.Chmod(n1Rendezvous, 0600) != nil {
		return first.ErrUnverified
	}
	stop := context.AfterFunc(ctx, func() { listener.Close() })
	defer stop()
	job := filepath.Join(n1Root, "job.plist")
	ops := n1ManagedJob()
	if active, e := ops.inspect(ctx); e != nil || active || !ops.stopped(ctx) {
		return first.ErrUnverified
	}
	defer func() {
		result = ops.finish(ctx, timeout, restart, result)
	}()
	ops.pending = true
	if err = n1LaunchControl(ctx, "bootstrap", job); err != nil {
		return err
	}
	var roles n1Participants
	defer roles.close()
	pins, err := roles.receive(ctx, listener, func(c *net.UnixConn, role string, job int) (first.PilotProcess, error) {
		p, e := broker.N1JobSender(c, role)
		if e != nil {
			return first.PilotProcess{}, first.ErrUnverified
		}
		if job == 0 {
			job = p.PID
		}
		if !pr.N1JobWriter(ctx, c, job, p.PID) {
			return first.PilotProcess{}, first.ErrUnverified
		}
		return p, nil
	})
	if err != nil {
		if errors.Is(err, errN1Bootstrap) {
			os.Stderr.WriteString("SysEng bootstrap not verified\n")
		} else {
			os.Stderr.WriteString("SysEng role handoff not verified\n")
		}
		return err
	}
	if err = n1CommissionJob(ctx, roles, pins, timeout); err != nil {
		os.Stderr.WriteString("SysEng commissioning not confirmed\n")
		return err
	}
	return nil
}

func (ops n1JobOps) finish(ctx context.Context, timeout time.Duration, restart bool, result error) error {
	if result != nil || restart {
		return errors.Join(result, ops.retire(ctx, timeout))
	}
	return nil
}
func n1CommissionJob(ctx context.Context, roles n1Participants, pins pr.N1RoleSet, timeout time.Duration) error {
	pair, err := socketPair()
	if err != nil {
		return err
	}
	defer closePair(pair)
	child, err := n1Child("controller", 462, 462, pair[1])
	if err != nil {
		return err
	}
	pair[1].Close()
	complete := false
	defer func() {
		if complete {
			child.Process.Release()
		} else {
			child.Process.Signal(syscall.SIGKILL)
			child.Wait()
		}
	}()
	raw, err := net.FileConn(pair[0])
	if err != nil {
		return err
	}
	defer raw.Close()
	grant, err := pr.SuperviseN1Enrollment(ctx, raw.(*net.UnixConn), child.Process.Pid)
	if err != nil {
		return err
	}
	if err = roles.distribute(ctx, grant, pins, timeout); err != nil {
		return err
	}
	complete = true
	return nil
}
