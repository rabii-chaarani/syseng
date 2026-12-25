//go:build syseng_pilot

package firstneeds

import (
	"bytes"
	"crypto/ed25519"

	"encoding/json"
	"errors"
	"io"
	"sync/atomic"
	"time"
)

const (
	pilotRoleProof byte = 21 + iota
	pilotChallenge
	pilotReply
	pilotAck
)

type pilotFrame struct {
	Body      []byte `json:"body"`
	Signature []byte `json:"signature"`
}

type PilotSigner struct {
	cred PilotRoleCredential
	key  ed25519.PrivateKey
	used atomic.Bool
}

type PilotBroker struct {
	cred PilotBrokerCredential
	key  ed25519.PrivateKey
	used atomic.Bool
}

func NewPilotSigner(cred PilotRoleCredential, key ed25519.PrivateKey, now time.Time) (*PilotSigner, error) {
	if cred.Verify(now) != nil || len(key) != ed25519.PrivateKeySize {
		return nil, ErrUnverified
	}
	role, err := cred.Enrollment.role(cred.Channel)
	if err != nil || !bytes.Equal(key.Public().(ed25519.PublicKey), role.Public) {
		return nil, ErrUnverified
	}
	return &PilotSigner{cred: cred, key: bytes.Clone(key)}, nil
}

func NewPilotBroker(cred PilotBrokerCredential, key ed25519.PrivateKey, now time.Time) (*PilotBroker, error) {
	if cred.Verify(now) != nil || len(key) != ed25519.PrivateKeySize ||
		!bytes.Equal(key.Public().(ed25519.PublicKey), cred.Enrollment.BrokerKey) {
		return nil, ErrUnverified
	}
	return &PilotBroker{cred: cred, key: bytes.Clone(key)}, nil
}

func (s *PilotSigner) spend() bool { return !s.used.Swap(true) }

func pilotSign(key ed25519.PrivateKey, body []byte) pilotFrame {
	return pilotFrame{Body: bytes.Clone(body), Signature: ed25519.Sign(key, body)}
}

func pilotVerifyFrame(data []byte, key ed25519.PublicKey, want []byte) error {
	var frame pilotFrame
	if decodePilotJSON(data, &frame) != nil || !bytes.Equal(data, pilotJSON(frame)) || !bytes.Equal(frame.Body, want) || !ed25519.Verify(key, frame.Body, frame.Signature) {
		return ErrUnverified
	}
	return nil
}

func pilotFrameBytes(body []byte, key ed25519.PrivateKey) ([]byte, error) {
	return json.Marshal(pilotSign(key, body))
}

func decodePilotJSON(data []byte, value any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return ErrUnverified
	}
	return nil
}

func pilotReadFrame(data []byte, key ed25519.PublicKey) (pilotFrame, error) {
	var frame pilotFrame
	if err := decodePilotJSON(data, &frame); err != nil || !bytes.Equal(data, pilotJSON(frame)) || len(frame.Signature) != ed25519.SignatureSize || !ed25519.Verify(key, frame.Body, frame.Signature) {
		return pilotFrame{}, ErrUnverified
	}
	return frame, nil
}

func pilotReadSigned[T any](data []byte, key ed25519.PublicKey) (T, error) {
	var value T
	f, err := pilotReadFrame(data, key)
	if err != nil || decodePilotJSON(f.Body, &value) != nil || !bytes.Equal(f.Body, pilotJSON(value)) {
		return value, ErrUnverified
	}
	return value, nil
}
