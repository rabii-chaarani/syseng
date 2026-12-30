//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"net"
)

func (fs n1AuthorityFiles) supervise(ctx context.Context, conn *net.UnixConn, inv []byte, present func() bool) error {
	h := n1Handoff{conn, ctx, present}
	pub := make(ed25519.PublicKey, ed25519.PublicKeySize)
	if !h.expect(n1RootKey, pub) {
		return errInstallation
	}
	if err := fs.createPermit(pub, inv); err != nil {
		return err
	}
	_, hash, err := fs.permit()
	if err != nil {
		return err
	}
	pin, err := hex.DecodeString(hash)
	if err != nil || !h.write(n1PermitPin, pin) {
		return errInstallation
	}
	var nonce [32]byte
	if !h.expect(n1Nonce, nonce[:]) || nonce == [32]byte{} || !h.write(n1ConsentReady, nil) {
		return errInstallation
	}
	if !h.expect(n1CandidateReady, nil) {
		return errInstallation
	}

	// Only the installer can publish. Recheck the exact controller-bound
	// engineer immediately before the exclusive rename, after syncing the file.
	if err := fs.commit(ctx, nonce, inv, h.confirmCommit); err != nil {
		return err
	}
	if _, err := fs.readCurrent(inv); err != nil || !h.write(n1Committed, nil) {
		return errInstallation
	}
	return nil
}

func (h n1Handoff) confirmCommit() bool {
	return h.write(n1CheckPeer, nil) && h.expect(n1CommitReady, nil) && h.active()
}
