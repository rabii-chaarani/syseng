//go:build syseng_pilot && cgo && darwin && arm64

package firstneeds

import (
	"context"
	"crypto/ed25519"
	"sync"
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
	challenge, err := pilotReadChallenge(data, s.cred.Enrollment, string(s.cred.Channel))
	if err != nil {
		return ErrUnverified
	}
	reply := pilotReplyBody(challenge.Body)
	if !pilotProcessMatches(s.cred.Enrollment.Broker) || w.send(pilotReply, marshalPilotFrame(s.key, reply)) != nil {
		return ErrUnverified
	}
	data, err = w.receive(ctx, pilotAck)
	if err != nil || !pilotProcessMatches(s.cred.Enrollment.Broker) ||
		pilotVerifyFrame(data, s.cred.Enrollment.BrokerKey, pilotAckBody(proof, challenge.Body, reply)) != nil {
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
	type pending struct {
		role PilotRoleEnrollment
		wire *machWire
	}
	links := make([]pending, 0, len(b.cred.Enrollment.Roles))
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
		links = append(links, pending{role: role, wire: w})
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	results := make(chan error, len(links))
	for _, p := range links {
		wg.Add(1)
		go func(p pending) {
			defer wg.Done()
			results <- b.servePeer(ctx, p.role, p.wire)
		}(p)
	}
	var result error
	for range links {
		if err := <-results; err != nil && result == nil {
			result = ErrUnverified
			cancel()
		}
	}
	wg.Wait()
	if result != nil || ctx.Err() != nil {
		return ErrUnverified
	}
	// XPC sends asynchronously. Keep both lanes open until the controller
	// has observed both peers verify their final signed acknowledgement.
	return confirm()
}

func (b *PilotBroker) servePeer(ctx context.Context, role PilotRoleEnrollment, w *machWire) error {
	if !pilotProcessMatches(b.cred.Enrollment.Broker) || !pilotProcessMatches(role.Process) || w.acceptPilot(ctx) != nil {
		return ErrUnverified
	}
	data, err := w.receive(ctx, pilotRoleProof)
	proof := pilotProofBody(b.cred.Enrollment, role)
	if err != nil || !pilotProcessMatches(role.Process) || pilotVerifyFrame(data, role.Public, proof) != nil {
		return ErrUnverified
	}
	nonce, err := pilotNonce()
	if err != nil {
		return ErrUnverified
	}
	challenge := pilotChallengeBody(b.cred.Enrollment, string(role.Channel), nonce)
	if !pilotProcessMatches(role.Process) || w.send(pilotChallenge, marshalPilotFrame(b.key, challenge)) != nil {
		return ErrUnverified
	}
	data, err = w.receive(ctx, pilotReply)
	reply := pilotReplyBody(challenge)
	if err != nil || !pilotProcessMatches(role.Process) || pilotVerifyFrame(data, role.Public, reply) != nil {
		return ErrUnverified
	}
	ack := pilotAckBody(proof, challenge, reply)
	if !pilotProcessMatches(role.Process) || w.send(pilotAck, marshalPilotFrame(b.key, ack)) != nil {
		return ErrUnverified
	}
	return nil
}

func (w *machWire) acceptPilot(ctx context.Context) error {
	hello, err := w.receive(ctx, roleHello)
	if err != nil || len(hello) != 0 || w.send(brokerHello, nil) != nil {
		w.close()
		return ErrUnverified
	}
	return nil
}

func pilotProcessMatches(expected PilotProcess) bool {
	actual, err := PilotProcessIdentity(expected.PID, expected.UID, expected.GID)
	return err == nil && actual == expected
}

func marshalPilotFrame(key ed25519.PrivateKey, body []byte) []byte {
	data, _ := pilotFrameBytes(body, key)
	return data
}
