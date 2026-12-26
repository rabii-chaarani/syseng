//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"net"
	"net/url"
	"os"
	"path/filepath"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

// The only fields that can change on renewal are the two role pins.
// Reconstructing the old signed bytes from the new scope rejects drift.
type n1Prior struct {
	Roles     [2]N1RolePin
	Signature [ed25519.SignatureSize]byte
	Receipt   [32]byte
	Proof     [ed25519.SignatureSize]byte
}

func (q n1Prior) message(l N1Launch) []byte {
	q.Proof = [64]byte{}
	data, _ := binary.Append([]byte("syseng/first-needs/resume/v1\x00"), binary.BigEndian, q)
	return append(data, l.message(l.Spec.State.ProofRevision)...)
}

func n1ResumeRequest(l N1Launch, m first.N1ActivationMetadata, key ed25519.PrivateKey) (n1Prior, error) {
	var q n1Prior
	receipt, e := hex.DecodeString(m.Receipt)
	if e != nil || len(receipt) != 32 || m.Spent == "" || len(m.Signature) != 64 || len(key) != 64 || !bytes.Equal(key.Public().(ed25519.PublicKey), l.BrokerKey) {
		return q, errInstallation
	}
	for i, r := range m.Spec.Roles {
		if r.PID <= 1 || r.PID > 1<<31-1 || len(r.Public) != 32 {
			return q, errInstallation
		}
		q.Roles[i] = N1RolePin{PID: uint32(r.PID), Key: [32]byte(r.Public)}
	}
	q.Receipt = [32]byte(receipt)
	q.Signature = [64]byte(m.Signature)
	q.Proof = [64]byte(ed25519.Sign(key, q.message(l)))
	return q, nil
}

func (q n1Prior) renewal(l N1Launch, root ed25519.PublicKey) (first.Renewal, error) {
	if !l.Restart || !l.signed(n1PermitRecord{ID: l.Spec.Installation, Root: root}, l.Spec.State.ProofRevision) || !ed25519.Verify(l.BrokerKey, q.message(l), q.Proof[:]) || q.Receipt == [32]byte{} {
		return first.Renewal{}, errInstallation
	}
	prior := l.Spec.Frozen()
	for i, p := range q.Roles {
		prior.Roles[i].PID = int64(p.PID)
		prior.Roles[i].Public = p.Key[:]
		for _, next := range l.Spec.Roles {
			if bytes.Equal(next.Public, p.Key[:]) {
				return first.Renewal{}, errInstallation
			}
		}
	}
	if prior.Verify(root, q.Signature[:]) != nil {
		return first.Renewal{}, errInstallation
	}
	return first.Renewal{Prior: prior, Next: l.Spec, Receipt: hex.EncodeToString(q.Receipt[:]), Signature: l.Signature}, nil
}

func N1RestartMode() (bool, error) {
	fs := installedN1Files()
	if _, e := fs.ready(); e != nil {
		return false, e
	}
	if _, e := os.Lstat(filepath.Join(fs.install, "registration")); os.IsNotExist(e) {
		return false, nil
	}
	fs.images = fs.publicRoles
	_, _, err := fs.permit()
	if err != nil {
		return false, err
	}
	data, err := fs.readPublic("current")
	if err != nil || fs.matchCurrent(data) != nil {
		return false, errInstallation
	}
	return true, nil
}

const (
	n1PriorRequest byte = 55 + iota
	n1Renewed
	n1Verified
)

// RequestRenewal is restricted to the new broker, its signed role set and
// the same live installer. Only this process may read the activation DB.
func (s *N1Stores) RequestRenewal(ctx context.Context, pipe *net.UnixConn, key ed25519.PrivateKey) (first.Renewal, error) {
	var no first.Renewal
	if s == nil || !s.launch.Restart || pipe == nil || s.launch.Broker.PID != os.Getpid() || CheckCodebaseGraphLocation(s.spec) != nil {
		return no, errInstallation
	}
	peer, e := s.files.installerPeer(pipe)
	if e != nil {
		return no, e
	}
	h := n1Handoff{pipe, ctx, peer}
	if !h.active() {
		return no, errInstallation
	}
	m, e := s.prior(ctx, h)
	if e != nil {
		return no, e
	}
	return h.requestRenewal(s.launch, m, key, s.candidate.Anchor.Root)
}
func (h n1Handoff) requestRenewal(l N1Launch, m first.N1ActivationMetadata, key ed25519.PrivateKey, root ed25519.PublicKey) (first.Renewal, error) {
	var no first.Renewal
	q, e := n1ResumeRequest(l, m, key)
	if e != nil {
		return no, e
	}
	r, e := q.renewal(l, root)
	if e != nil {
		return no, e
	}
	data, _ := binary.Append(nil, binary.BigEndian, q)
	r.Permit = make([]byte, 64)
	if !h.write(n1PriorRequest, data) || !h.expect(n1Renewed, r.Permit) || !r.Authorized(root) {
		return no, errInstallation
	}
	return r, nil
}

func (s *N1Stores) prior(ctx context.Context, h n1Handoff) (first.N1ActivationMetadata, error) {
	var no first.N1ActivationMetadata
	release, e := s.Acquire(ctx)
	if e != nil {
		return no, e
	}
	defer release()
	if !h.active() || n1CleanFiles(s.spec, false) != nil {
		return no, errInstallation
	}
	pins, e := pinN1Files(s.spec)
	if e != nil {
		return no, e
	}
	m, e := readN1Prior(ctx, s.spec.Control, s.spec.Journal, s.candidate.Anchor.Root)
	if e != nil || !pins.current() || !h.active() || s.current(ctx) != nil {
		return no, errInstallation
	}
	return m, nil
}
func readN1Prior(ctx context.Context, control, path string, root ed25519.PublicKey) (first.N1ActivationMetadata, error) {
	var no first.N1ActivationMetadata
	uri := (&url.URL{Scheme: "file", Path: control, RawQuery: "mode=ro&_pragma=query_only(1)"}).String()
	db, e := sql.Open("sqlite", uri)
	if e != nil {
		return no, e
	}
	defer db.Close()
	tx, e := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return no, e
	}
	defer tx.Rollback()
	journal := (&url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro"}).String()
	if _, e = tx.ExecContext(ctx, "ATTACH DATABASE ? AS reservation", journal); e != nil {
		return no, e
	}
	return first.ReadN1ActivationMetadata(ctx, tx, pilotProject, root)
}
