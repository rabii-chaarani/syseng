//go:build syseng_pilot

package firstneeds

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"sync/atomic"
	"time"
)

const pilotProbePayload = "syseng codebasegraph pilot no-op probe v1"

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

func pilotProofBody(e PilotEnrollment, role PilotRoleEnrollment) []byte {
	b := pilotPrefix(pilotRoleProof, e.Generation, string(role.Channel))
	b = binary.BigEndian.AppendUint32(b, uint32(role.Process.PID))
	b = binary.BigEndian.AppendUint32(b, uint32(role.Process.UID))
	b = binary.BigEndian.AppendUint64(b, role.Process.Lifetime)
	b = append(b, role.Public...)
	return b
}

func pilotChallengeBody(e PilotEnrollment, channel string, nonce [32]byte) []byte {
	return append(append(pilotPrefix(pilotChallenge, e.Generation, channel), nonce[:]...), pilotProbePayload...)
}

func pilotReplyBody(challenge []byte) []byte {
	h := sha256.Sum256(challenge)
	return append([]byte("syseng/codebasegraph/pilot-reply/v1\x00"), h[:]...)
}

func pilotAckBody(proof, challenge, reply []byte) []byte {
	b := []byte("syseng/codebasegraph/pilot-ack/v1\x00")
	for _, raw := range [][]byte{proof, challenge, reply} {
		h := sha256.Sum256(raw)
		b = append(b, h[:]...)
	}
	return b
}

func pilotPrefix(kind byte, generation, channel string) []byte {
	b := []byte("syseng/codebasegraph/pilot-message/v1\x00")
	b = append(b, kind)
	b = binary.BigEndian.AppendUint16(b, uint16(len(generation)))
	b = append(b, generation...)
	b = binary.BigEndian.AppendUint16(b, uint16(len(channel)))
	b = append(b, channel...)
	return b
}

func pilotSign(key ed25519.PrivateKey, body []byte) pilotFrame {
	return pilotFrame{Body: bytes.Clone(body), Signature: ed25519.Sign(key, body)}
}

func pilotVerifyFrame(data []byte, key ed25519.PublicKey, want []byte) error {
	var frame pilotFrame
	if decodePilotJSON(data, &frame) != nil || !bytes.Equal(frame.Body, want) || !ed25519.Verify(key, frame.Body, frame.Signature) {
		return ErrUnverified
	}
	return nil
}

func pilotNonce() ([32]byte, error) {
	var nonce [32]byte
	_, err := rand.Read(nonce[:])
	return nonce, err
}

func pilotChallengeMatches(body []byte, e PilotEnrollment, channel string, nonce [32]byte) bool {
	want := pilotChallengeBody(e, channel, nonce)
	return len(body) == len(want) && bytes.Equal(body, want)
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
	if err := decodePilotJSON(data, &frame); err != nil || len(frame.Signature) != ed25519.SignatureSize || !ed25519.Verify(key, frame.Body, frame.Signature) {
		return pilotFrame{}, ErrUnverified
	}
	return frame, nil
}

func pilotReadChallenge(data []byte, enrollment PilotEnrollment, channel string) (pilotFrame, error) {
	frame, err := pilotReadFrame(data, enrollment.BrokerKey)
	if err != nil {
		return pilotFrame{}, err
	}
	prefix := pilotPrefix(pilotChallenge, enrollment.Generation, channel)
	if len(frame.Body) != len(prefix)+32+len(pilotProbePayload) || !bytes.Equal(frame.Body[:len(prefix)], prefix) ||
		!bytes.Equal(frame.Body[len(prefix)+32:], []byte(pilotProbePayload)) {
		return pilotFrame{}, ErrUnverified
	}
	return frame, nil
}
