//go:build syseng_pilot && cgo && darwin && arm64

package firstneeds

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"testing"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type pilotScript struct {
	e        PilotEnrollment
	key      ed25519.PrivateKey
	index    int
	fault    string
	answered *int
	cancel   context.CancelFunc
	question bc.UC01ManagedMessageChallenge
	response pilotAnswer
	seen     bool
	early    bool
}

func (s *pilotScript) livePilot(PilotProcess) bool { return s.fault != "disconnect" }
func (s *pilotScript) receive(ctx context.Context, kind byte) ([]byte, error) {
	switch kind {
	case roleHello:
		return nil, nil
	case pilotRoleProof:
		body := pilotProofBody(s.e, s.e.Roles[s.index])
		switch s.fault {
		case "malformed":
			body = []byte("{")
		case "changed":
			body = bytes.Replace(body, []byte("attempt/"), []byte("other/"), 1)
		case "stale":
			body = bytes.Replace(body, []byte(Digest(s.e.Bytes())), []byte("old"), 1)
		case "role":
			body = pilotProofBody(s.e, s.e.Roles[1-s.index])
		}
		return marshalPilotFrame(s.key, body), nil
	case pilotReply:
		if s.fault == "cancel" {
			s.cancel()
		}
		if s.fault == "lost" {
			return nil, ErrUnverified
		}
		s.response = pilotResponse(s.question, "receiver-id")
		if s.fault == "replay" {
			s.response.Request.ChallengeId = "earlier"
		}
		if s.fault == "replacement" {
			s.response.Request.Scope.AcceptedConnectionIdentity = "another"
		}
		if s.fault == "scope" {
			s.response.Reply.Scope.PolicyRevision = "changed"
		}
		(*s.answered)++
		return marshalPilotFrame(s.key, pilotJSON(s.response)), nil
	}
	return nil, ErrUnverified
}

func (s *pilotScript) send(kind byte, data []byte) error {
	switch kind {
	case brokerHello:
		return nil
	case pilotChallenge:
		frame, err := pilotReadFrame(data, s.e.BrokerKey)
		if err != nil || json.Unmarshal(frame.Body, &s.question) != nil {
			return ErrUnverified
		}
		return nil
	case pilotAck:
		if *s.answered != 2 {
			s.early = true
			return ErrUnverified
		}
		if s.fault == "altered-reply" {
			data[0] ^= 1
		}
		if pilotVerifyFrame(data, s.e.BrokerKey, pilotReplyBody(s.response)) != nil {
			return ErrUnverified
		}
		s.seen = s.fault != "lost-receipt"
		return nil
	}
	return ErrUnverified
}

func TestPilotBothProofsBeforeReply(t *testing.T) {
	for _, fault := range []string{"", "malformed", "stale", "changed", "role", "replay", "replacement", "scope", "cancel", "lost", "disconnect", "altered-reply", "lost-receipt"} {
		for index := 0; index < 2; index++ {
			t.Run(fault+"/"+string(pilotChannels[index]), func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				now := time.Now()
				e, root, bk, roles := pilotTestEnrollment(t, now)
				cred := PilotBrokerCredential{Enrollment: e, Root: root.Public().(ed25519.PublicKey), Signature: ed25519.Sign(root, e.Bytes()), Secrets: [2][32]byte{{1}, {2}}}
				broker, err := NewPilotBroker(cred, bk, now)
				if err != nil {
					t.Fatal(err)
				}
				answered := 0
				var links [2]pilotLink
				var peers [2]*pilotScript
				for i, r := range e.Roles {
					peers[i] = &pilotScript{e: e, key: roles[i], index: i, answered: &answered, cancel: cancel}
					links[i] = pilotLink{r, peers[i]}
				}
				peers[index].fault = fault
				err = broker.exchange(ctx, links, func() error {
					if !peers[0].seen || !peers[1].seen {
						return ErrUnverified
					}
					return nil
				})
				if (err == nil) != (fault == "") || peers[0].early || peers[1].early {
					t.Fatalf("unexpected release or result %v", err)
				}
				if fault != "" && fault != "lost-receipt" && fault != "altered-reply" && (peers[0].seen || peers[1].seen) {
					t.Fatal("premature reply")
				}
			})
		}
	}
}
