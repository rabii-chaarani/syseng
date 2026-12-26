//go:build syseng_pilot && cgo && darwin && arm64

package firstneeds

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"time"
)

func (s *PilotSigner) ServeMach(ctx context.Context) error {
	if !s.spend() {
		return ErrUnverified
	}
	defer clear(s.key)
	defer clear(s.cred.Secret[:])
	if s.cred.Verify(time.Now()) != nil {
		return ErrUnverified
	}
	role, err := s.cred.Enrollment.role(s.cred.Channel)
	if err != nil || !pilotProcessMatches(s.cred.Enrollment.Broker) || !pilotProcessMatches(role.Process) {
		return ErrUnverified
	}
	pin := MachPin{Service: role.Service, Hash: s.cred.Enrollment.Broker.CodeHash,
		PID: s.cred.Enrollment.Broker.PID, UID: s.cred.Enrollment.Broker.UID, Secret: s.cred.Secret}
	w, err := openWire(pin, s.cred.Enrollment.Generation, string(s.cred.Channel), false)
	if err != nil {
		return ErrUnverified
	}
	defer w.close()
	if w.stamp != s.cred.Enrollment.Broker.Lifetime || !pilotProcessMatches(s.cred.Enrollment.Broker) || w.hello(ctx) != nil {
		return ErrUnverified
	}
	proof := pilotProofBody(s.cred.Enrollment, role)
	if !pilotProcessMatches(s.cred.Enrollment.Broker) || w.send(pilotRoleProof, marshalPilotFrame(s.key, proof)) != nil {
		return ErrUnverified
	}
	data, err := w.receive(ctx, pilotChallenge)
	if err != nil || !pilotProcessMatches(s.cred.Enrollment.Broker) {
		return ErrUnverified
	}
	var sent pilotMessage
	q, err := pilotReadSigned[bc.UC01ManagedMessageChallenge](data, s.cred.Enrollment.BrokerKey)
	if err != nil || json.Unmarshal(proof, &sent) != nil || q.ChallengeId == "" || q.Scope.AcceptedConnectionIdentity == "" || ctx.Err() != nil ||
		!bytes.Equal(pilotJSON(q), pilotJSON(pilotQuestion(s.cred.Enrollment, role, sent, q.Scope.AcceptedConnectionIdentity, q.ChallengeId))) {
		return ErrUnverified
	}
	answer := pilotResponse(q, rand.Text())
	if !pilotProcessMatches(s.cred.Enrollment.Broker) || w.send(pilotReply, marshalPilotFrame(s.key, pilotJSON(answer))) != nil {
		return ErrUnverified
	}
	data, err = w.receive(ctx, pilotAck)
	if err != nil || ctx.Err() != nil || s.cred.Verify(time.Now()) != nil || !pilotProcessMatches(s.cred.Enrollment.Broker) ||
		pilotVerifyFrame(data, s.cred.Enrollment.BrokerKey, pilotReplyBody(answer)) != nil {
		return ErrUnverified
	}
	return nil
}

func (b *PilotBroker) ServeMach(ctx context.Context, confirm func() error) error {
	if b.used.Swap(true) {
		return ErrUnverified
	}
	defer clear(b.key)
	defer clear(b.cred.Secrets[:])
	if confirm == nil || b.cred.Verify(time.Now()) != nil || !pilotProcessMatches(b.cred.Enrollment.Broker) {
		return ErrUnverified
	}
	var links [2]pilotLink
	for i, role := range b.cred.Enrollment.Roles {
		if !pilotProcessMatches(role.Process) {
			return ErrUnverified
		}
		pin := MachPin{Service: role.Service, Hash: role.Process.CodeHash, PID: role.Process.PID, UID: role.Process.UID, Secret: b.cred.Secrets[i]}
		w, err := openWire(pin, b.cred.Enrollment.Generation, string(role.Channel), true)
		if err != nil {
			return ErrUnverified
		}
		defer w.close()
		if w.stamp != role.Process.Lifetime {
			return ErrUnverified
		}
		links[i] = pilotLink{role, w}
	}
	return b.exchange(ctx, links, confirm)
}

type pilotPort interface {
	send(byte, []byte) error
	receive(context.Context, byte) ([]byte, error)
	livePilot(PilotProcess) bool
}
type pilotLink struct {
	role PilotRoleEnrollment
	port pilotPort
}

func (b *PilotBroker) exchange(ctx context.Context, links [2]pilotLink, confirm func() error) error {
	var answers [2]pilotAnswer
	var observed api.AgentAttempt
	for i, l := range links {
		if l.role.Channel != pilotChannels[i] || ctx.Err() != nil {
			return ErrUnverified
		}
		hello, err := l.port.receive(ctx, roleHello)
		if err != nil || len(hello) != 0 || l.port.send(brokerHello, nil) != nil {
			return ErrUnverified
		}
		data, err := l.port.receive(ctx, pilotRoleProof)
		if err != nil {
			return ErrUnverified
		}
		m, err := pilotReadSigned[pilotMessage](data, l.role.Public)
		if err != nil || m.MessageID == "" || m.Session != Digest(b.cred.Enrollment.Bytes()) {
			return ErrUnverified
		}
		if i == 0 {
			observed, err = pilotDispatch(b.cred.Enrollment, m.Payload)
			if err != nil {
				return ErrUnverified
			}
		} else if m.MessageID == answers[0].Request.MessageIdentity || !bytes.Equal(m.Payload, pilotJSON(observed)) {
			return ErrUnverified
		}
		answers[i], err = b.proveMessage(ctx, l, m)
		if err != nil {
			return ErrUnverified
		}
	}
	// Neither lane gets a reply until both actual signed messages agree.
	for _, l := range links {
		if !l.port.livePilot(l.role.Process) || ctx.Err() != nil || b.cred.Verify(time.Now()) != nil {
			return ErrUnverified
		}
	}
	for i, l := range links {
		if ctx.Err() != nil || !l.port.livePilot(l.role.Process) || l.port.send(pilotAck, marshalPilotFrame(b.key, pilotReplyBody(answers[i]))) != nil {
			return ErrUnverified
		}
	}
	if ctx.Err() != nil || confirm() != nil || ctx.Err() != nil || b.cred.Verify(time.Now()) != nil {
		return ErrUnverified
	}
	return nil
}

func (b *PilotBroker) proveMessage(ctx context.Context, l pilotLink, m pilotMessage) (pilotAnswer, error) {
	q := pilotQuestion(b.cred.Enrollment, l.role, m, rand.Text(), rand.Text())
	if ctx.Err() != nil || !l.port.livePilot(l.role.Process) || l.port.send(pilotChallenge, marshalPilotFrame(b.key, pilotJSON(q))) != nil {
		return pilotAnswer{}, ErrUnverified
	}
	data, err := l.port.receive(ctx, pilotReply)
	if err != nil {
		return pilotAnswer{}, ErrUnverified
	}
	a, err := pilotReadSigned[pilotAnswer](data, l.role.Public)
	if err != nil || a.Reply.ChallengeId == q.MessageIdentity || a.Reply.ChallengeId == "" || a.Reply.ChallengeId == q.ChallengeId || !bytes.Equal(pilotJSON(a), pilotJSON(pilotResponse(q, a.Reply.ChallengeId))) {
		return pilotAnswer{}, ErrUnverified
	}
	return a, nil
}

func (w *machWire) livePilot(p PilotProcess) bool {
	return w.stamp == p.Lifetime && w.live() && pilotProcessMatches(p)
}

func pilotProcessMatches(expected PilotProcess) bool {
	actual, err := PilotProcessIdentity(expected.PID, expected.UID, expected.GID)
	return err == nil && actual == expected
}

func marshalPilotFrame(key ed25519.PrivateKey, body []byte) []byte {
	data, _ := pilotFrameBytes(body, key)
	return data
}
