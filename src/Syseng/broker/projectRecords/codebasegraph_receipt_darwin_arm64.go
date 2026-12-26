//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
)

type n1ReceiptRecord struct {
	Permit, Candidate, Transition string
}

func (fs n1AuthorityFiles) validCandidate(c N1Candidate, inventory []byte) (string, error) {
	p, hash, err := fs.permit()
	if err != nil || !bytes.Equal(p.Root, c.Anchor.Root) || c.Consent.VerifyPackage(c.Anchor, c.Package, inventory) != nil {
		return "", errInstallation
	}
	return hash, nil
}

func (fs n1AuthorityFiles) saveCandidate(c N1Candidate, inventory []byte, live func() bool) error {
	if _, err := n1Directory(fs.controller, fs.controllerID, fs.controllerGroup, 0700); err != nil {
		return err
	}
	hash, err := fs.validCandidate(c, inventory)
	if err != nil {
		return err
	}
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return publishN1File(filepath.Join(fs.controller, "candidate"), data, 0600, func() bool {
		_, got, e := fs.permit()
		return e == nil && hash == got && live()
	})
}

// Only this public candidate file is read from the controller's private
// directory by the installer. The signing key is never an installer input.
func (fs n1AuthorityFiles) readCandidate(inventory []byte) (N1Candidate, []byte, error) {
	var empty N1Candidate
	if _, err := n1Directory(fs.controller, fs.controllerID, fs.controllerGroup, 0700); err != nil {
		return empty, nil, err
	}
	data, err := readN1File(filepath.Join(fs.controller, "candidate"), fs.controllerID, fs.controllerGroup, 0600)
	if err != nil {
		return empty, nil, err
	}
	c, err := canonicalDraftRuleJSON[N1Candidate](data)
	if err != nil {
		return empty, nil, err
	}
	record, err := fs.receiptFor(c, inventory)
	return c, record, err
}

func (fs n1AuthorityFiles) receiptFor(c N1Candidate, inventory []byte) ([]byte, error) {
	permit, err := fs.validCandidate(c, inventory)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	return json.Marshal(n1ReceiptRecord{permit, draftDigest(data), c.Anchor.TransitionDigest})
}

// The broker receives a public candidate on its private handoff. It
// cannot traverse the controller's private directory to read one.
func (fs n1AuthorityFiles) verifySupplied(c N1Candidate, inventory []byte) error {
	want, err := fs.receiptFor(c, inventory)
	if err != nil {
		return err
	}
	return fs.matchCurrent(want)
}

func (fs n1AuthorityFiles) commit(ctx context.Context, challenge [32]byte, inv []byte, live func() bool) error {
	release, err := fs.exclusive(ctx)
	if err != nil {
		return err
	}
	defer release()
	c, receipt, err := fs.readCandidate(inv)
	if err != nil || c.Consent.Challenge != challenge {
		return errInstallation
	}
	err = publishN1File(filepath.Join(fs.authority, "current"), receipt, 0444, func() bool {
		_, now, e := fs.readCandidate(inv)
		return e == nil && bytes.Equal(receipt, now) && ctx.Err() == nil && live() && ctx.Err() == nil
	})
	if err != nil {
		return err
	}
	// Only a completed receipt flush may create this witness. It does not
	// authorize a second rename after a crash or a lost acknowledgement.
	return publishN1File(filepath.Join(fs.authority, "synced"), []byte(draftDigest(receipt)), 0444, func() bool {
		got, e := fs.readPublic("current")
		return e == nil && bytes.Equal(got, receipt)
	})
}

func (fs n1AuthorityFiles) readCurrent(inventory []byte) (N1Candidate, error) {
	candidate, want, err := fs.readCandidate(inventory)
	if err != nil {
		return N1Candidate{}, err
	}
	if err := fs.matchCurrent(want); err != nil {
		return N1Candidate{}, err
	}
	return candidate, nil
}

func (fs n1AuthorityFiles) matchCurrent(want []byte) error {
	got, err := fs.readPublic("current")
	if err != nil || !bytes.Equal(want, got) {
		return errInstallation
	}
	witness, err := fs.readPublic("synced")
	if err != nil || string(witness) != draftDigest(got) {
		return errInstallation
	}
	if _, _, err = fs.permit(); err != nil {
		return err
	}
	return nil
}
