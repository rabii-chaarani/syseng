//go:build syseng_pilot && cgo && darwin && arm64

package firstneeds

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"testing"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestPilotEnrollmentIsOneUseAndRoleBound(t *testing.T) {
	now := time.Now()
	enrollment, root, broker, roles := pilotTestEnrollment(t, now)
	signature := ed25519.Sign(root, enrollment.Bytes())
	secret := [32]byte{1}
	credential := PilotRoleCredential{Enrollment: enrollment, Root: root.Public().(ed25519.PublicKey), Signature: signature,
		Channel: bc.UC01ManagedChannelAgentDispatch, Secret: secret}
	signer, err := NewPilotSigner(credential, roles[0], now)
	if err != nil || !signer.spend() || signer.spend() {
		t.Fatalf("enrollment was not consumed exactly once: %v", err)
	}
	if credential.Verify(time.Unix(enrollment.ExpiresAt, 0)) == nil {
		t.Fatal("accepted an expired direct enrollment")
	}
	credential.Channel = bc.UC01ManagedChannelHostObservation
	if _, err := NewPilotSigner(credential, roles[0], now); err == nil {
		t.Fatal("accepted a role-swapped enrollment")
	}

	brokerCredential := PilotBrokerCredential{Enrollment: enrollment, Root: root.Public().(ed25519.PublicKey), Signature: signature,
		Secrets: [2][32]byte{{1}, {2}}}
	if _, err := NewPilotBroker(brokerCredential, broker, now); err != nil {
		t.Fatalf("valid broker enrollment rejected: %v", err)
	}
	brokerCredential.Secrets[1] = brokerCredential.Secrets[0]
	if brokerCredential.Verify(now) == nil {
		t.Fatal("accepted a reused channel secret")
	}
}

func TestPilotSignedProbeBindsExactReceivedBytes(t *testing.T) {
	now := time.Now()
	enrollment, root, broker, _ := pilotTestEnrollment(t, now)
	_ = root
	channel := string(bc.UC01ManagedChannelHostObservation)
	var nonce [32]byte
	for i := range nonce {
		nonce[i] = byte(i + 1)
	}
	body := pilotChallengeBody(enrollment, channel, nonce)
	data, err := json.Marshal(pilotSign(broker, body))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pilotReadChallenge(data, enrollment, channel); err != nil {
		t.Fatalf("valid signed probe rejected: %v", err)
	}
	body[len(body)-1] ^= 1
	data, err = json.Marshal(pilotSign(broker, body))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pilotReadChallenge(data, enrollment, channel); err == nil {
		t.Fatal("accepted changed probe bytes")
	}
}

func TestPilotProcessIdentityBindsGIDPathLifetimeAndCode(t *testing.T) {
	process, err := PilotProcessIdentity(os.Getpid(), os.Geteuid(), os.Getegid())
	if err != nil {
		t.Fatalf("read own native process identity: %v", err)
	}
	if process.Lifetime == 0 || process.Path == "" || process.CodeHash == "" || !pilotProcessMatches(process) {
		t.Fatalf("incomplete native process identity: %+v", process)
	}
	fileHash, err := PilotFileCodeHash(process.Path)
	if err != nil || fileHash != process.CodeHash {
		t.Fatalf("running image does not match its installed code identity: %v", err)
	}
	if _, err := PilotProcessIdentity(process.PID, process.UID, process.GID+1); err == nil {
		t.Fatal("accepted a wrong effective GID")
	}
	process.Lifetime++
	if pilotProcessMatches(process) {
		t.Fatal("accepted a replacement process generation")
	}
}

func pilotTestEnrollment(t *testing.T, now time.Time) (PilotEnrollment, ed25519.PrivateKey, ed25519.PrivateKey, [2]ed25519.PrivateKey) {
	t.Helper()
	rootPublic, root, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	brokerPublic, broker, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	var roles [2]ed25519.PrivateKey
	var rolePublic [2]ed25519.PublicKey
	for i := range roles {
		rolePublic[i], roles[i], err = ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
	}
	codeHash := func(n int) string { return fmt.Sprintf("%040x", n) }
	process := func(pid, uid, gid, hash int, name string) PilotProcess {
		return PilotProcess{PID: pid, UID: uid, GID: gid, Lifetime: uint64(1000 + pid), CodeHash: codeHash(hash),
			Path: "/private/var/db/syseng-codebasegraph-pilot/" + name}
	}
	enrollment := PilotEnrollment{Generation: fmt.Sprintf("%064x", 45), IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Minute).Unix(),
		Controller: process(9001, PilotControllerUID, PilotControllerGID, 1, "controller"),
		Broker:     process(9002, PilotBrokerUID, PilotBrokerGID, 2, "broker"), BrokerKey: brokerPublic,
		Roles: [2]PilotRoleEnrollment{
			{Channel: pilotChannels[0], Service: "local.syseng.codebasegraph.pilot.adapter", Process: process(9003, PilotDesktopUID, PilotDesktopGID, 3, "adapter"), Public: rolePublic[0]},
			{Channel: pilotChannels[1], Service: "local.syseng.codebasegraph.pilot.host", Process: process(9004, PilotDesktopUID, PilotDesktopGID, 4, "host"), Public: rolePublic[1]},
		}}
	_ = rootPublic
	return enrollment, root, broker, roles
}

func TestPilotRefusalClearsEnrollment(t *testing.T) {
	now := time.Now()
	e, root, bk, roles := pilotTestEnrollment(t, now)
	sig := ed25519.Sign(root, e.Bytes())
	pub := root.Public().(ed25519.PublicKey)
	peer, err := NewPilotSigner(PilotRoleCredential{Enrollment: e, Root: pub, Signature: sig, Channel: pilotChannels[0], Secret: [32]byte{1}}, roles[0], now)
	if err != nil {
		t.Fatal(err)
	}
	broker, err := NewPilotBroker(PilotBrokerCredential{Enrollment: e, Root: pub, Signature: sig, Secrets: [2][32]byte{{1}, {2}}}, bk, now)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if peer.ServeMach(ctx) == nil || broker.ServeMach(ctx, func() error { t.Fatal("confirmed refused probe"); return nil }) == nil {
		t.Fatal("unexpected acceptance")
	}
	empty := make([]byte, ed25519.PrivateKeySize)
	if peer.cred.Secret != [32]byte{} || broker.cred.Secrets != [2][32]byte{} || !bytes.Equal(peer.key, empty) || !bytes.Equal(broker.key, empty) {
		t.Fatal("terminal refusal retained role credentials")
	}
}

// Use a running, unmodified macOS system logger as an independent UID fixture.
func TestPilotSystemIdentity(t *testing.T) {
	raw := os.Getenv("SYSENG_TEST_SYSLOGD_PID")
	if raw == "" {
		t.Skip("requires a running system logger")
	}
	pid, err := strconv.Atoi(raw)
	if err != nil || os.Geteuid() == 0 {
		t.Fatal("requires a non-root caller and system logger PID")
	}
	got, err := PilotProcessIdentity(pid, 0, 0)
	if err != nil || got.Path != "/usr/sbin/syslogd" || !pilotProcessMatches(got) {
		t.Fatalf("system logger identity unavailable: %v", err)
	}
	// The system logger is universal and can run a different arm64e slice
	// from the static API default. Pilot role images are thin arm64 builds.
	matched := false
	for _, arch := range []string{"arm64e", "arm64e.x1"} {
		details, err := exec.Command("/usr/bin/codesign", "-dvvv", "--arch", arch, got.Path).CombinedOutput()
		if err == nil && bytes.Contains(details, []byte("\nCDHash="+got.CodeHash+"\n")) {
			matched = true
			break
		}
	}
	if !matched {
		t.Fatal("system logger signature missing from installed ARM images")
	}
	if _, err := PilotProcessIdentity(pid, os.Geteuid(), 0); err == nil {
		t.Fatal("wrong UID accepted")
	}
}
