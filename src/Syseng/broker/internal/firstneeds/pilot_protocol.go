//go:build syseng_pilot

package firstneeds

import (
	"bytes"
	"crypto/ed25519"
	"sync/atomic"
	"time"
)

const (
	pilotRoleProof byte = 21 + iota
	pilotChallenge
	pilotReply
	pilotAck
)

type pilotFrame = signedFrame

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
	return signFrame(key, body)
}

func pilotVerifyFrame(data []byte, key ed25519.PublicKey, want []byte) error {
	return verifyFrame(data, key, want)
}

func pilotFrameBytes(body []byte, key ed25519.PrivateKey) ([]byte, error) {
	return marshalSignedBytes(body, key)
}

func decodePilotJSON(data []byte, value any) error {
	return decodeSignedJSON(data, value)
}

func pilotReadFrame(data []byte, key ed25519.PublicKey) (pilotFrame, error) {
	return readSignedFrame(data, key)
}

func pilotReadSigned[T any](data []byte, key ed25519.PublicKey) (T, error) {
	return readSignedJSON[T](data, key)
}
