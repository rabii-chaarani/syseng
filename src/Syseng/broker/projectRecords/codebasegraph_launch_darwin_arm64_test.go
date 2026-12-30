//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"crypto/ed25519"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"testing"
)

func TestN1LaunchRequiresSignedLiveScope(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(nil)
	p := n1PermitRecord{Root: pub, ID: "installation"}
	brokerKey, _, _ := ed25519.GenerateKey(nil)
	s := pilotTestPaths(testPilotRoot)
	s.Installation = p.ID
	s.Caller = api.AuthenticatedCaller{ProjectId: pilotProject, PrincipalId: "codex", Role: api.CallerRoleAgent}
	s.Profile = "syseng-codebasegraph"
	s.EntrySHA256 = n1EntryDigest
	s.State.Version, s.State.ProofID, s.State.ProofRevision, s.State.PolicyRevision = "empty", "proof", "generation", "policy"
	for i, ch := range []bc.UC01ManagedChannel{bc.UC01ManagedChannelAgentDispatch, bc.UC01ManagedChannelHostObservation} {
		role, _, _ := ed25519.GenerateKey(nil)
		s.Roles[i] = first.Role{Channel: ch, Public: role, PID: int64(40 + i)}
	}
	l := N1Launch{Engineer: [32]byte{1}, Spec: s, Signature: ed25519.Sign(key, s.Bytes()), BrokerKey: brokerKey}
	l.Broker = first.PilotProcess{PID: 20, UID: 461, GID: 461, Lifetime: 12}
	l.Controller = first.PilotProcess{PID: 21, UID: 462, GID: 462, Lifetime: 13}
	l.Adapter = first.PilotProcess{PID: 40, UID: 501, GID: 20, Lifetime: 14}
	l.Host = first.PilotProcess{PID: 41, UID: 501, GID: 20, Lifetime: 15}
	l.Proof = ed25519.Sign(key, l.message("receipt"))
	if !l.signed(p, "receipt") {
		t.Fatal("signed manifest rejected")
	}
	if l.signed(p, "other") {
		t.Fatal("receipt reuse")
	}
	if _, err := BindN1Stores(t.Context(), l, N1Candidate{}, nil, nil); err == nil {
		t.Fatal("accepted ambient caller")
	}
	for _, mode := range []string{"generation", "image", "caller", "broker-key", "pid", "role", "signature"} {
		changed := l.frozen()
		switch mode {
		case "generation":
			changed.Controller.Lifetime++
		case "image":
			changed.Broker.CodeHash = "other"
		case "caller":
			changed.Spec.Caller.PrincipalId = "other"
		case "broker-key":
			changed.BrokerKey[0] ^= 1
		case "pid":
			changed.Host.PID++
		case "role":
			changed.Adapter, changed.Host = changed.Host, changed.Adapter
		case "signature":
			changed.Signature[0] ^= 1
		}
		if changed.signed(p, "receipt") {
			t.Fatal(mode)
		}
	}
}
