//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"crypto/ed25519"
	"encoding/binary"
	"io"
	"os"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// The installer supplies only process IDs and ephemeral public keys. Each
// side obtains the image and lifetime from the OS and derives the same scope.
type N1RolePin struct {
	PID uint32
	Key [ed25519.PublicKeySize]byte
}
type N1RoleSet struct{ Broker, Adapter, Host N1RolePin }

func (r N1RoleSet) manifest(p n1PermitRecord, receipt string, child int, observe func(int, int, int) (first.PilotProcess, error)) (N1Launch, error) {
	var l N1Launch
	seenPID := map[int]bool{child: true}
	if child < 2 || len(p.Root) != ed25519.PublicKeySize || p.ID == "" || receipt == "" {
		return l, errInstallation
	}
	seenKey := map[[32]byte]bool{{}: true, [32]byte(p.Root): true}
	for _, role := range []N1RolePin{r.Broker, r.Host, r.Adapter} {
		if role.PID < 2 || role.PID > 1<<31-1 || seenPID[int(role.PID)] || seenKey[role.Key] {
			return l, errInstallation
		}
		seenPID[int(role.PID)], seenKey[role.Key] = true, true
	}
	for _, v := range []struct {
		process       *first.PilotProcess
		pid, uid, gid int
	}{
		{&l.Controller, child, 462, 462}, {&l.Broker, int(r.Broker.PID), 461, 461},
		{&l.Adapter, int(r.Adapter.PID), 501, 20}, {&l.Host, int(r.Host.PID), 501, 20},
	} {
		got, e := observe(v.pid, v.uid, v.gid)
		if e != nil || got.PID != v.pid || got.UID != v.uid || got.GID != v.gid || got.Lifetime == 0 {
			return N1Launch{}, errInstallation
		}
		*v.process = got
	}
	l.BrokerKey = r.Broker.Key[:]
	base := bc.BoundModelSelection{Scope: bc.EvidenceScope{ProjectId: pilotProject, SnapshotId: pilotSnapshot}, ModelEntry: pilotEntry}
	l.Spec = installation{
		Installation: p.ID, Profile: "syseng-codebasegraph", EntrySHA256: n1EntryDigest,
		Caller:  api.AuthenticatedCaller{ProjectId: pilotProject, PrincipalId: "codex", Role: api.CallerRoleAgent},
		State:   first.State{Base: base, Version: first.Digest([]byte("first:" + p.ID)), ProofID: p.ID, ProofRevision: receipt, PolicyRevision: pilotInventory},
		Records: pilotRecords, Journal: pilotRoot + "/journal/state.sqlite", Control: pilotRoot + "/activation/state.sqlite",
		Roles: [2]first.Role{
			{Channel: bc.UC01ManagedChannelAgentDispatch, Public: r.Adapter.Key[:], PID: int64(r.Adapter.PID)},
			{Channel: bc.UC01ManagedChannelHostObservation, Public: r.Host.Key[:], PID: int64(r.Host.PID)},
		},
	}
	return l, nil
}

const (
	n1LaunchRequest byte = 48 + iota
	n1LaunchResponse
	n1LaunchComplete
	n1LaunchAccepted
)

func (h n1Handoff) requestRoles(roles N1RoleSet, l *N1Launch, p n1PermitRecord, receipt string) error {
	data, err := binary.Append(nil, binary.BigEndian, roles)
	var response [2*ed25519.SignatureSize + 32]byte
	if err != nil || !h.write(n1LaunchRequest, data) || !h.expect(n1LaunchResponse, response[:]) {
		return errInstallation
	}
	l.Signature = response[:ed25519.SignatureSize:ed25519.SignatureSize]
	l.Proof = response[ed25519.SignatureSize : 2*ed25519.SignatureSize : 2*ed25519.SignatureSize]
	copy(l.Engineer[:], response[2*ed25519.SignatureSize:])
	if !l.signed(p, receipt) {
		return errInstallation
	}
	return nil
}

func (h n1Handoff) confirmRoles(issuer ed25519.PrivateKey, receipt string, resolve func(N1RoleSet) (N1Launch, error)) error {
	var pins N1RoleSet
	data := make([]byte, binary.Size(pins))
	if len(issuer) != ed25519.PrivateKeySize || !h.expect(n1LaunchRequest, data) {
		return errInstallation
	}
	if _, e := binary.Decode(data, binary.BigEndian, &pins); e != nil {
		return errInstallation
	}
	l, err := resolve(pins)
	if err != nil || l.Restart != (l.Engineer == [32]byte{}) || !h.active() {
		return errInstallation
	}
	l.sign(issuer, receipt)
	if !h.write(n1LaunchResponse, append(append(l.Signature, l.Proof...), l.Engineer[:]...)) {
		return errInstallation
	}
	return nil
}

// ConfirmLaunch follows a completed engineer enrollment exchange. Status
// service calls have no commission or signing key.
func (c *N1Commission) ConfirmLaunch(engineer [32]byte) (first.PilotProcess, error) {
	var installed first.PilotProcess
	if c == nil || c.link == nil || !c.link.published.Load() || c.link.confirmed.Swap(true) || !c.current() {
		return first.PilotProcess{}, errInstallation
	}
	l := c.link
	fs := l.files
	p, _, err := fs.permit()
	if err != nil {
		return first.PilotProcess{}, err
	}
	candidate, err := fs.readCurrent(c.inventory)
	if err != nil || candidate.Consent.Challenge != l.nonce {
		return first.PilotProcess{}, errInstallation
	}
	receipt := candidate.Anchor.TransitionDigest
	err = l.confirmRoles(l.key, receipt, func(pins N1RoleSet) (N1Launch, error) {
		launch, e := pins.manifest(p, receipt, os.Getpid(), first.PilotProcessIdentity)
		if e != nil || !fs.liveRoles(launch, p) || fs.verifySupplied(candidate, c.inventory) != nil || !c.current() {
			return N1Launch{}, errInstallation
		}
		installed = launch.Broker
		launch.Engineer = engineer
		return launch, nil
	})
	if err != nil {
		return first.PilotProcess{}, err
	}
	return installed, l.confirmLaunchComplete()
}

// The installer cannot exit while its controller is still verifying the
// final message. Keep both endpoints live until the receipt has been read.
func (h n1Handoff) finishLaunch() error {
	if !h.write(n1LaunchComplete, nil) || !h.expect(n1LaunchAccepted, nil) {
		return errInstallation
	}
	return h.conn.CloseWrite()
}

func (h n1Handoff) confirmLaunchComplete() error {
	if !h.expect(n1LaunchComplete, nil) || !h.write(n1LaunchAccepted, nil) {
		return errInstallation
	}
	var extra [1]byte
	if n, err := h.conn.Read(extra[:]); n != 0 || err != io.EOF || h.ctx.Err() != nil {
		return errInstallation
	}
	return nil
}

func (l *N1Launch) sign(issuer ed25519.PrivateKey, receipt string) {
	l.Signature = ed25519.Sign(issuer, l.Spec.Bytes())
	l.Proof = ed25519.Sign(issuer, l.message(receipt))
}
