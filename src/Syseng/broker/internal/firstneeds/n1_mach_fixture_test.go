//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
	"os"
	"sync/atomic"
	"testing"
)

type n1MachTestPairType struct {
	spec        InstallSpec
	endpoints   [2]*N1MachEndpoint
	clients     [2]*N1MachClient
	serverWires [2]*n1MachMemoryWire
	clientWires [2]*n1MachMemoryWire
}

type n1MachTestPacket struct {
	kind byte
	data []byte
}

type n1MachMemoryWire struct {
	incoming    chan n1MachTestPacket
	outgoing    chan n1MachTestPacket
	proofBodies chan []byte
	closed      atomic.Bool
	dropAck     atomic.Bool
	dropBroker  atomic.Bool
}

func newN1MachTestPair(t *testing.T) *n1MachTestPairType {
	t.Helper()
	rootPublic, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	brokerPublic, brokerKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	var roleKeys [2]ed25519.PrivateKey
	var roles [2]Role
	channels := [2]bc.UC01ManagedChannel{bc.UC01ManagedChannelAgentDispatch, bc.UC01ManagedChannelHostObservation}
	for i := range roles {
		public, key, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		roleKeys[i] = key
		roles[i] = Role{Channel: channels[i], Public: public, PID: int64(os.Getpid())}
	}
	caller := api.AuthenticatedCaller{PrincipalId: "test-agent", ProjectId: "codebaseGraph", Role: api.CallerRoleAgent}
	spec := InstallSpec{Installation: "test-installation", Caller: caller, Profile: "codebasegraph", State: State{PolicyRevision: "policy/initial"}, Roles: roles}
	identity, err := PilotProcessIdentity(os.Getpid(), os.Geteuid(), os.Getegid())
	if err != nil {
		t.Fatal(err)
	}
	pair := &n1MachTestPairType{spec: spec}
	manifest := Digest(spec.Bytes())
	for i, role := range roles {
		service, _ := n1MachService(i, role.Channel)
		toServer := make(chan n1MachTestPacket, 16)
		toClient := make(chan n1MachTestPacket, 16)
		serverWire := &n1MachMemoryWire{incoming: toServer, outgoing: toClient}
		clientWire := &n1MachMemoryWire{incoming: toClient, outgoing: toServer, proofBodies: make(chan []byte, 32)}
		pin := MachPin{Service: service, Hash: identity.CodeHash, PID: identity.PID, UID: identity.UID, Secret: [32]byte{byte(i + 1)}}
		base := &MachEndpoint{wire: &machWire{pin: pin, stamp: identity.Lifetime}, role: role, spec: spec,
			manifest: manifest, controller: Digest(rootPublic), connection: fmt.Sprintf("connection/%d", i), accepted: true}
		pair.endpoints[i] = &N1MachEndpoint{base: base, wire: serverWire, role: role, spec: spec, manifest: manifest,
			controller: base.controller, connection: base.connection, brokerKey: brokerKey, brokerIdentity: identity,
			accepted: true, seenMessages: make(map[string]bool), seenProofs: make(map[string]bool), seenChallenges: make(map[string]bool),
			seenReplyChallenges: make(map[string]bool)}
		signer := &LaunchSigner{key: roleKeys[i], channel: role.Channel, installation: spec.Installation, manifest: manifest,
			caller: spec.Caller, used: make(map[string]bool)}
		pair.clients[i] = &N1MachClient{wire: clientWire, role: role, spec: spec, manifest: manifest, roleKey: roleKeys[i],
			brokerPublic: brokerPublic, identity: identity, brokerPin: pin, brokerPeer: identity, signer: signer,
			hello: true, seenChallenges: make(map[string]bool), seenProofs: make(map[string]bool),
			seenReplyChallenges: make(map[string]bool)}
		pair.clientWires[i] = clientWire
		pair.serverWires[i] = serverWire
	}
	return pair
}

func (p *n1MachTestPairType) dispatchAttempt(t *testing.T, requestID string) (api.AgentDispatch, api.AgentAttempt) {
	t.Helper()
	session := Digest(p.spec.Bytes())
	attemptID, err := observationwire.ScopeSessionRequestID(session, requestID)
	if err != nil {
		t.Fatal(err)
	}
	call, err := observationwire.DecodeNativeDesignCall(json.RawMessage(`{"problemInput":{"text":"Trace the selected source inputs","supportingMaterialReferences":[]}}`))
	if err != nil {
		t.Fatal(err)
	}
	fingerprint, err := observationwire.NativeDesignFingerprint(call)
	if err != nil {
		t.Fatal(err)
	}
	attempt := api.AgentAttempt{Caller: p.spec.Caller, ProfileId: p.spec.Profile, AttemptId: attemptID,
		Operation: observationwire.DesignOperation, ActualRoute: observationwire.DesignOperation, RequestFingerprint: &fingerprint}
	return api.AgentDispatch{Attempt: attempt, Request: call}, attempt
}

func (p *n1MachTestPairType) admissionRequest(attempt api.AgentAttempt, purpose string) Request {
	exchange := bc.EvidenceExchange{InvocationId: "invocation/" + attempt.AttemptId, RequestId: "request/" + attempt.AttemptId}
	return Request{Purpose: purpose, Exchange: exchange, Interview: owner.FirstNeedsOrderObservations{Caller: p.spec.Caller,
		Exchange: exchange, AdmittedAttemptId: attempt.AttemptId, InterviewFingerprint: *attempt.RequestFingerprint}}
}

func (p *n1MachTestPairType) receivedAttempt(i int) api.AgentAttempt {
	if p.endpoints[i].pending.received.Dispatch != nil {
		return p.endpoints[i].pending.received.Dispatch.Attempt
	}
	return *p.endpoints[i].pending.received.Attempt
}

func (w *n1MachMemoryWire) send(kind byte, data []byte) error {
	if w.closed.Load() {
		return ErrUnverified
	}
	if kind == n1RoleWire && w.proofBodies != nil {
		var frame signedFrame
		var head struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(data, &frame) == nil && json.Unmarshal(frame.Body, &head) == nil && head.Type == "proof" {
			w.proofBodies <- bytes.Clone(frame.Body)
		}
	}
	if kind == n1RoleWire && w.dropAck.Load() {
		var ack n1MachAck
		if json.Unmarshal(data, &ack) == nil && ack.Type == "ack" && w.dropAck.Swap(false) {
			return nil
		}
	}
	if kind == n1BrokerWire && w.dropBroker.Swap(false) {
		return nil
	}
	w.outgoing <- n1MachTestPacket{kind: kind, data: bytes.Clone(data)}
	return nil
}

func (w *n1MachMemoryWire) receive(ctx context.Context, kind byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case packet := <-w.incoming:
		if packet.kind != kind || w.closed.Load() {
			return nil, ErrUnverified
		}
		return bytes.Clone(packet.data), nil
	}
}

func (w *n1MachMemoryWire) receiveN1(ctx context.Context, kind byte) ([]byte, error) {
	return w.receive(ctx, kind)
}

func (w *n1MachMemoryWire) receiveN1Hello(ctx context.Context, kind byte) ([]byte, error) {
	return w.receive(ctx, kind)
}

func (w *n1MachMemoryWire) live() bool { return !w.closed.Load() }
func (w *n1MachMemoryWire) close()     { w.closed.Store(true) }
