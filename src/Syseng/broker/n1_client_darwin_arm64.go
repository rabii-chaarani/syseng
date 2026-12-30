//go:build syseng_codebasegraph && cgo

package broker

import (
	"crypto/ed25519"
	"io"
)

func (w *n1Wire) status() ([32]byte, error) {
	if w.send(n1Status, nil) != nil {
		return [32]byte{}, errN1Link
	}
	return w.readID(n1Receipt)
}

func (w *n1Wire) begin() ([32]byte, error) {
	if w.send(n1Enroll, nil) != nil {
		return [32]byte{}, errN1Link
	}
	return w.readID(n1Challenge)
}

func (w *n1Wire) readID(expected byte) ([32]byte, error) {
	data, err := w.expect(expected)
	if err != nil || len(data) != 32 || [32]byte(data) == [32]byte{} {
		return [32]byte{}, errN1Link
	}
	if expected == n1Receipt {
		if w.send(n1Received, nil) != nil {
			return [32]byte{}, errN1Link
		}
		// Keep the client alive through the controller's final audit-token check.
		// EOF releases the socket only. The validated receipt above is the evidence.
		var extra [1]byte
		if n, e := w.conn.Read(extra[:]); n != 0 || e != io.EOF || w.ctx.Err() != nil {
			return [32]byte{}, errN1Link
		}
	}
	return [32]byte(data), nil
}

func (w *n1Wire) submit(key ed25519.PublicKey, proof []byte) ([32]byte, error) {
	if len(key) != ed25519.PublicKeySize || len(proof) != ed25519.SignatureSize {
		return [32]byte{}, errN1Link
	}
	var frame [n1ProofSize]byte
	copy(frame[:], key)
	copy(frame[ed25519.PublicKeySize:], proof)
	if w.send(n1Proof, frame[:]) != nil {
		return [32]byte{}, errN1Link
	}
	return w.readID(n1Receipt)
}
