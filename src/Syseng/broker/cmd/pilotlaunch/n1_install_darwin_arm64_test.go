//go:build syseng_codebasegraph && cgo

package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"testing"
	"time"

	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

func TestN1InstallerRefusesAmbientRole(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("unprivileged test only")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if runN1Installer(ctx) == nil || runN1Bootstrap(ctx) == nil {
		t.Fatal("unprivileged job startup")
	}
}

func TestN1TicketSeparation(t *testing.T) {
	var l pr.N1Launch
	var pins pr.N1RoleSet
	for i, p := range []*pr.N1RolePin{&pins.Broker, &pins.Adapter, &pins.Host} {
		key, _, _ := ed25519.GenerateKey(nil)
		p.PID = uint32(400 + i)
		p.Key = [32]byte(key)
	}
	l.Broker.PID = int(pins.Broker.PID)
	l.Adapter.PID = int(pins.Adapter.PID)
	l.Host.PID = int(pins.Host.PID)
	l.BrokerKey = pins.Broker.Key[:]
	l.Spec.Roles[0].Public = pins.Adapter.Key[:]
	l.Spec.Roles[1].Public = pins.Host.Key[:]
	data := []byte("private-policy")
	inventory := []byte("private-inventory")
	candidate := pr.N1Candidate{Package: data}
	b, clients, err := n1Tickets(pins, l, candidate, inventory, time.Minute)
	if err != nil || b.Secrets[0] == b.Secrets[1] || !bytes.Equal(b.Candidate.Package, data) || !bytes.Equal(b.Inventory, inventory) {
		t.Fatal("invalid private handoff", err)
	}
	for i, c := range clients {
		raw, err := json.Marshal(c)
		if err != nil || c.Secret == [32]byte{} || c.Secret != b.Secrets[i] || bytes.Contains(raw, []byte("Candidate")) || bytes.Contains(raw, []byte("Inventory")) {
			t.Fatal("wrong recipient")
		}
	}
	pins.Host, pins.Adapter = pins.Adapter, pins.Host
	if _, _, err = n1Tickets(pins, l, candidate, inventory, time.Minute); err == nil {
		t.Fatal("assigned secrets to swapped roles")
	}
}

func TestN1RestartTicketsForbidDesign(t *testing.T) {
	var pins pr.N1RoleSet
	var launch pr.N1Launch
	launch.Restart = true
	for i, p := range []*pr.N1RolePin{&pins.Broker, &pins.Adapter, &pins.Host} {
		k, _, _ := ed25519.GenerateKey(nil)
		p.Key = [32]byte(k)
		p.PID = uint32(i + 2)
	}
	launch.Broker.PID = 2
	launch.BrokerKey = pins.Broker.Key[:]
	launch.Adapter.PID = 3
	launch.Spec.Roles[0].Public = pins.Adapter.Key[:]
	launch.Host.PID = 4
	launch.Spec.Roles[1].Public = pins.Host.Key[:]
	b, clients, e := n1Tickets(pins, launch, pr.N1Candidate{Package: []byte("fixture")}, []byte("inventory"), time.Second)
	if e != nil || !b.Launch.Restart || !clients[0].Renew || !clients[1].Renew {
		t.Fatal("renewal entered ordinary Design route", e)
	}
}
