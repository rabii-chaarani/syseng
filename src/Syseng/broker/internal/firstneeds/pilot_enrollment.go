//go:build syseng_pilot

package firstneeds

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

const pilotEnrollmentDomain = "syseng/codebasegraph/pilot-enrollment/v1\x00"

const (
	PilotBrokerUID     = 461
	PilotBrokerGID     = 461
	PilotControllerUID = 462
	PilotControllerGID = 462
	PilotDesktopUID    = 501
	PilotDesktopGID    = 20
)

var pilotChannels = [2]bc.UC01ManagedChannel{
	bc.UC01ManagedChannelAgentDispatch,
	bc.UC01ManagedChannelHostObservation,
}

type PilotProcess struct {
	PID      int    `json:"pid"`
	UID      int    `json:"uid"`
	GID      int    `json:"gid"`
	Lifetime uint64 `json:"lifetime"`
	CodeHash string `json:"codeHash"`
	Path     string `json:"path"`
}

type PilotRoleEnrollment struct {
	Channel bc.UC01ManagedChannel `json:"channel"`
	Service string                `json:"service"`
	Process PilotProcess          `json:"process"`
	Public  ed25519.PublicKey     `json:"public"`
}

type PilotEnrollment struct {
	Generation string                 `json:"generation"`
	IssuedAt   int64                  `json:"issuedAt"`
	ExpiresAt  int64                  `json:"expiresAt"`
	Controller PilotProcess           `json:"controller"`
	Broker     PilotProcess           `json:"broker"`
	BrokerKey  ed25519.PublicKey      `json:"brokerKey"`
	Roles      [2]PilotRoleEnrollment `json:"roles"`
}

type PilotRoleCredential struct {
	Enrollment PilotEnrollment       `json:"enrollment"`
	Root       ed25519.PublicKey     `json:"root"`
	Signature  []byte                `json:"signature"`
	Channel    bc.UC01ManagedChannel `json:"channel"`
	Secret     [32]byte              `json:"secret"`
}

type PilotBrokerCredential struct {
	Enrollment PilotEnrollment   `json:"enrollment"`
	Root       ed25519.PublicKey `json:"root"`
	Signature  []byte            `json:"signature"`
	Secrets    [2][32]byte       `json:"secrets"`
}

func PilotService(channel bc.UC01ManagedChannel) (string, error) {
	switch channel {
	case bc.UC01ManagedChannelAgentDispatch:
		return "local.syseng.codebasegraph.pilot.adapter", nil
	case bc.UC01ManagedChannelHostObservation:
		return "local.syseng.codebasegraph.pilot.host", nil
	default:
		return "", ErrUnverified
	}
}

func (p PilotProcess) valid(uid, gid int) bool {
	decoded, err := hex.DecodeString(p.CodeHash)
	return p.PID > 1 && p.UID == uid && p.GID == gid && p.Lifetime != 0 && err == nil && len(decoded) == 20 &&
		p.CodeHash == strings.ToLower(p.CodeHash) && strings.HasPrefix(p.Path, "/private/var/db/syseng-codebasegraph-pilot/") &&
		!strings.ContainsRune(p.Path, 0)
}

func (e PilotEnrollment) Bytes() []byte {
	b, _ := json.Marshal(e)
	return append([]byte(pilotEnrollmentDomain), b...)
}

func (e PilotEnrollment) Verify(root ed25519.PublicKey, signature []byte, now time.Time) error {
	if len(root) != ed25519.PublicKeySize || !ed25519.Verify(root, e.Bytes(), signature) ||
		len(e.Generation) != 64 || e.Generation != strings.ToLower(e.Generation) || e.IssuedAt <= 0 || e.ExpiresAt <= e.IssuedAt ||
		e.ExpiresAt-e.IssuedAt > 120 || now.Unix() < e.IssuedAt || now.Unix() >= e.ExpiresAt ||
		!e.Controller.valid(PilotControllerUID, PilotControllerGID) || !e.Broker.valid(PilotBrokerUID, PilotBrokerGID) || !e.Broker.CodeHashDistinct(e.Controller) ||
		len(e.BrokerKey) != ed25519.PublicKeySize || bytes.Equal(e.BrokerKey, root) {
		return ErrUnverified
	}
	seenPID := map[int]bool{e.Controller.PID: true, e.Broker.PID: true}
	seenHash := map[string]bool{e.Controller.CodeHash: true, e.Broker.CodeHash: true}
	seenKey := map[string]bool{string(e.BrokerKey): true, string(root): true}
	for i, role := range e.Roles {
		service, err := PilotService(pilotChannels[i])
		if err != nil || role.Channel != pilotChannels[i] || role.Service != service || !role.Process.valid(PilotDesktopUID, PilotDesktopGID) ||
			len(role.Public) != ed25519.PublicKeySize || seenPID[role.Process.PID] || seenHash[role.Process.CodeHash] || seenKey[string(role.Public)] {
			return ErrUnverified
		}
		seenPID[role.Process.PID], seenHash[role.Process.CodeHash], seenKey[string(role.Public)] = true, true, true
	}
	return nil
}

func (p PilotProcess) CodeHashDistinct(other PilotProcess) bool { return p.CodeHash != other.CodeHash }

func (c PilotRoleCredential) Verify(now time.Time) error {
	if c.Enrollment.Verify(c.Root, c.Signature, now) != nil || c.Secret == [32]byte{} {
		return ErrUnverified
	}
	if i := pilotRoleIndex(c.Channel); i < 0 {
		return ErrUnverified
	} else if c.Enrollment.Roles[i].Channel != c.Channel || c.Enrollment.Roles[i].Service == "" {
		return ErrUnverified
	}
	return nil
}

func (c PilotBrokerCredential) Verify(now time.Time) error {
	if c.Enrollment.Verify(c.Root, c.Signature, now) != nil || c.Secrets[0] == [32]byte{} || c.Secrets[1] == [32]byte{} || c.Secrets[0] == c.Secrets[1] {
		return ErrUnverified
	}
	return nil
}

func pilotRoleIndex(channel bc.UC01ManagedChannel) int {
	for i, expected := range pilotChannels {
		if expected == channel {
			return i
		}
	}
	return -1
}

func (e PilotEnrollment) role(channel bc.UC01ManagedChannel) (PilotRoleEnrollment, error) {
	i := pilotRoleIndex(channel)
	if i < 0 {
		return PilotRoleEnrollment{}, errors.New("pilot role unavailable")
	}
	return e.Roles[i], nil
}
