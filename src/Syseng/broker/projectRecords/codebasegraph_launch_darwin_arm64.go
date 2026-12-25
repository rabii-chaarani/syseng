//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"path/filepath"
	"sync/atomic"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

// N1Launch carries the public controller-signed facts for this generation.
// It contains neither a creation grant nor any role's private key.
type N1Launch struct {
	Restart                           bool
	Engineer                          [32]byte
	Spec                              first.InstallSpec
	Broker, Controller, Host, Adapter first.PilotProcess
	BrokerKey                         ed25519.PublicKey
	Signature, Proof                  []byte
}

func (l N1Launch) frozen() N1Launch {
	l.Spec = l.Spec.Frozen()
	l.BrokerKey = bytes.Clone(l.BrokerKey)
	l.Signature = bytes.Clone(l.Signature)
	l.Proof = bytes.Clone(l.Proof)
	return l
}

func (l N1Launch) message(receipt string) []byte {
	l.Proof = nil
	data, _ := json.Marshal(struct {
		Receipt string
		Launch  N1Launch
	}{receipt, l})
	return append([]byte("syseng/first-needs/roles/v1\x00"), data...)
}

func (l N1Launch) signed(p n1PermitRecord, receipt string) bool {
	s := l.Spec
	if l.Restart != (l.Engineer == [32]byte{}) || s.Installation != p.ID || s.Profile != "syseng-codebasegraph" || s.EntrySHA256 != n1EntryDigest || s.Verify(p.Root, l.Signature) != nil {
		return false
	}
	if len(l.BrokerKey) != ed25519.PublicKeySize || bytes.Equal(l.BrokerKey, p.Root) {
		return false
	}
	if int64(l.Adapter.PID) != s.Roles[0].PID || int64(l.Host.PID) != s.Roles[1].PID {
		return false
	}
	for _, r := range s.Roles {
		if bytes.Equal(r.Public, l.BrokerKey) {
			return false
		}
	}
	return ed25519.Verify(p.Root, l.message(receipt), l.Proof)
}

func (fs n1AuthorityFiles) liveLaunch(l N1Launch, p n1PermitRecord) bool {
	pins, err := fs.storagePins()
	if err != nil || pins != p.Stores {
		return false
	}
	return fs.liveRoles(l, p)
}

func (fs n1AuthorityFiles) liveRoles(l N1Launch, p n1PermitRecord) bool {
	pins := p.Stores
	for _, role := range []struct {
		process  first.PilotProcess
		name     string
		uid, gid int
		image    n1RoleFile
	}{
		{l.Controller, "controller", 462, 462, p.Images[1]},
		{l.Broker, "broker", 461, 461, pins.Images[1]},
		{l.Host, "host", 501, 20, pins.Images[2]},
		{l.Adapter, "adapter", 501, 20, pins.Images[3]},
	} {
		actual, e := first.PilotProcessIdentity(role.process.PID, role.uid, role.gid)
		if e != nil || actual != role.process || actual.Path != filepath.Join(fs.install, role.name) || actual.CodeHash != role.image.Hash {
			return false
		}
	}
	return true
}

// BindN1Stores verifies the handoff without consulting the controller's private
// directory. The broker keeps both installed connections live through use.
func BindN1Stores(ctx context.Context, launch N1Launch, candidate N1Candidate, inventory []byte, live func() bool) (*N1Stores, error) {
	l := launch.frozen()
	if ctx == nil || ctx.Err() != nil || live == nil || l.Broker.PID != os.Getpid() || CheckCodebaseGraphLocation(l.Spec) != nil {
		return nil, errInstallation
	}
	fs := installedN1Files()
	fs.images = fs.publicRoles
	p, _, err := fs.permit()
	if err != nil || !l.signed(p, candidate.Anchor.TransitionDigest) {
		return nil, errInstallation
	}
	candidate.Anchor.Root = bytes.Clone(candidate.Anchor.Root)
	candidate.Consent.EngineerKey = bytes.Clone(candidate.Consent.EngineerKey)
	candidate.Package = bytes.Clone(candidate.Package)
	s := &N1Stores{launch: l, fresh: new(atomic.Bool), spec: l.Spec, files: fs, candidate: candidate, inventory: bytes.Clone(inventory)}
	s.live = func() bool { return live() && fs.liveLaunch(l, p) }
	s.lock = func(ctx context.Context) (func(), error) { return fs.lock(ctx, p.Stores.Lock, false) }
	release, err := s.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	release()
	return s, nil
}

// InstalledRoot is the public check for installed desktop roles. No role
// trusts an issuer key delivered by a configuration or by a client.
func (l N1Launch) InstalledRoot() (ed25519.PublicKey, error) {
	fs := installedN1Files()
	fs.images = fs.publicRoles
	p, permit, err := fs.permit()
	if err != nil {
		return nil, err
	}
	raw, err := fs.readPublic("current")
	if err != nil || fs.matchCurrent(raw) != nil {
		return nil, errInstallation
	}
	r, err := canonicalDraftRuleJSON[n1ReceiptRecord](raw)
	if err != nil || r.Permit != permit || r.Transition != l.Spec.State.ProofRevision || !l.signed(p, r.Transition) || !registeredPilotStores(461, 461, l.Spec) || !fs.liveRoles(l, p) {
		return nil, errInstallation
	}
	return p.Root, nil
}

func (l N1Launch) Pin(index int, secret [32]byte, server bool) (first.MachPin, error) {
	if index < 0 || index >= 2 || secret == [32]byte{} {
		return first.MachPin{}, errInstallation
	}
	role := l.Broker
	if server {
		role = [2]first.PilotProcess{l.Adapter, l.Host}[index]
	}
	service := [2]string{N1JobLabel + ".adapter", N1JobLabel + ".host"}[index]
	return first.MachPin{Service: service, PID: role.PID, UID: role.UID, Hash: role.CodeHash, Secret: secret}, nil
}

func (l N1Launch) RegisteredBridge(hash string) bool {
	fs := installedN1Files()
	fs.images = fs.publicRoles
	p, _, err := fs.permit()
	return err == nil && hash != "" && p.Stores.Images[4].Hash == hash && l.signed(p, l.Spec.State.ProofRevision)
}
