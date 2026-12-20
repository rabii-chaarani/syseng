//go:build syseng_enrollment

package nativeSetup_test

import (
	"crypto/ed25519"
	"sync"
	"testing"
	"time"

	e "github.com/rabii-chaarani/syseng/src/Syseng/nativeSetup/enrollment"
)

type trial struct {
	now    time.Time
	roster e.Roster
	live   bool
	ctl    *e.Controller
}

func key(seed byte) ed25519.PrivateKey {
	b := make([]byte, 32)
	b[0] = seed
	return ed25519.NewKeyFromSeed(b)
}
func makeTrial(t *testing.T) *trial {
	t.Helper()
	f := &trial{now: time.Unix(500, 0), live: true}
	f.roster = e.Roster{Generation: [32]byte{1}, Start: 499, End: 520, Session: 100015}
	f.roster.Scope = e.ScopeDigest()
	for role := e.Broker; role <= e.Dispatch; role++ {
		f.roster.Grants[role-1] = f.roster.GrantID(role)
	}
	for i := range f.roster.Roles {
		f.roster.Roles[i] = e.Identity{Version: uint32(i + 1), PID: uint32(10 + i), Born: uint64(11 + i), CDHash: [20]byte{byte(i + 1)}}
	}
	f.ctl = e.NewController(f.roster, key(1), func() time.Time { return f.now }, func(r e.Roster) bool { return f.live && r == f.roster })
	if f.ctl == nil {
		t.Fatal("controller not initialized")
	}
	return f
}
func (f *trial) offer(t *testing.T, role e.Role) (*e.Participant, e.Proof) {
	t.Helper()
	p := e.NewParticipant(f.roster, role, key(byte(role)+1), func() time.Time { return f.now }, func(r e.Roster) bool { return f.live && r == f.roster })
	ch, err := f.ctl.Begin(role)
	if err != nil {
		t.Fatal(err)
	}
	proof, err := p.Respond(ch)
	if err != nil {
		t.Fatal(err)
	}
	return p, proof
}
func TestAllRolesAndRetirement(t *testing.T) {
	f := makeTrial(t)
	for _, r := range []e.Role{e.Broker, e.Host, e.Dispatch} {
		p, proof := f.offer(t, r)
		receipt, err := f.ctl.Consume(r, proof)
		if err != nil {
			t.Fatal(err)
		}
		ack, err := p.Acknowledge(receipt)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.ctl.Observation(r); err == nil {
			t.Fatal("premature observation")
		}
		if f.ctl.Confirm(r, ack) != nil || f.ctl.Ready() {
			t.Fatal("premature enrollment")
		}
		if f.ctl.Closed(r) != nil {
			t.Fatal("closure")
		}
		a, err := f.ctl.Observation(r)
		b, other := p.Observation()
		if err != nil || other != nil || a != b {
			t.Fatal("mismatched receipt")
		}
	}
	if !f.ctl.Ready() {
		t.Fatal("missing cohort")
	}
	f.roster.Roles[e.Host].Born++
	if f.ctl.Ready() {
		t.Fatal("replaced host")
	}
	f.roster.Roles[e.Host].Born--
	if f.ctl.Ready() {
		t.Fatal("revived retired enrollment")
	}
}
func TestInvalidProof(t *testing.T) {
	for _, kind := range []string{"signature", "wrong lane", "nonce", "key", "stale", "expired", "loss", "replacement"} {
		t.Run(kind, func(t *testing.T) {
			f := makeTrial(t)
			_, p := f.offer(t, e.Host)
			role := e.Host
			switch kind {
			case "signature":
				p.Signature[0] ^= 1
			case "wrong lane":
				role = e.Dispatch
			case "nonce":
				p.Nonce[0] ^= 1
			case "key":
				p.Public[0] ^= 1
			case "stale":
				f.roster.Generation[0]++
			case "expired":
				f.now = time.Unix(f.roster.End, 0)
			case "loss":
				f.live = false
			case "replacement":
				f.roster.Roles[e.ControllerRole].PID++
			}
			if _, err := f.ctl.Consume(role, p); err == nil {
				t.Fatal("accepted mismatch")
			}
		})
	}
}
func TestSpendOnceEvenIfAckLost(t *testing.T) {
	f := makeTrial(t)
	_, p := f.offer(t, e.Broker)
	var wg sync.WaitGroup
	accepted := make(chan bool, 8)
	for range 8 {
		wg.Go(func() { _, err := f.ctl.Consume(e.Broker, p); accepted <- err == nil })
	}
	wg.Wait()
	close(accepted)
	n := 0
	for ok := range accepted {
		if ok {
			n++
		}
	}
	if n != 1 || !f.ctl.Spent(e.Broker) {
		t.Fatal("expected exactly one irreversible spend", n)
	}
	f.ctl.Retire()
	if _, err := f.ctl.Begin(e.Broker); err == nil || !f.ctl.Spent(e.Broker) {
		t.Fatal("refunded consumed grant")
	}
}
func TestReflectedAndUnacknowledged(t *testing.T) {
	f := makeTrial(t)
	p, proof := f.offer(t, e.Dispatch)
	receipt, err := f.ctl.Consume(e.Dispatch, proof)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Acknowledge(proof.Signature); err == nil {
		t.Fatal("reflected proof")
	}
	if f.ctl.Confirm(e.Dispatch, receipt) == nil || !f.ctl.Spent(e.Dispatch) {
		t.Fatal("bad ack refunded grant")
	}
	if f.ctl.Closed(e.Dispatch) == nil {
		t.Fatal("missing acknowledgment")
	}
}

func TestGrantContextIsAuthenticated(t *testing.T) {
	for _, name := range []string{"version", "generation", "session", "lifetime", "image", "expiry", "controller", "challenge"} {
		t.Run(name, func(t *testing.T) {
			f := makeTrial(t)
			other := f.roster
			challenge, err := f.ctl.Begin(e.Dispatch)
			if err != nil {
				t.Fatal(err)
			}
			switch name {
			case "version":
				other.Roles[e.Host].Version++
			case "generation":
				other.Generation[0]++
				for role := e.Broker; role <= e.Dispatch; role++ {
					other.Grants[role-1] = other.GrantID(role)
				}
			case "session":
				other.Session++
			case "lifetime":
				other.Roles[e.Host].Born++
			case "image":
				other.Roles[e.Dispatch].CDHash[3]++
			case "expiry":
				other.End++
			case "controller":
				challenge.Public[0] ^= 1
			case "challenge":
				challenge.Nonce[0] ^= 1
			}
			p := e.NewParticipant(other, e.Dispatch, key(4), func() time.Time { return f.now }, func(r e.Roster) bool { return r == other })
			proof, err := p.Respond(challenge)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.ctl.Consume(e.Dispatch, proof); err == nil || f.ctl.Spent(e.Dispatch) {
				t.Fatal("accepted mismatched transcript")
			}
		})
	}
}
func TestRefusePrematureAndAliasedRoster(t *testing.T) {
	f := makeTrial(t)
	for _, mutation := range []func(*e.Roster){
		func(r *e.Roster) { r.Scope[0] ^= 1 }, func(r *e.Roster) { r.Grants[1] = r.Grants[2] },
		func(r *e.Roster) { r.Start = 501 }, func(r *e.Roster) { r.End = 500 },
		func(r *e.Roster) { r.Roles[1].PID = r.Roles[0].PID },
		func(r *e.Roster) { r.Roles[2].CDHash = r.Roles[3].CDHash },
		func(r *e.Roster) { r.Roles[3].Born = 0 },
	} {
		r := f.roster
		mutation(&r)
		if e.NewController(r, key(1), func() time.Time { return f.now }, func(e.Roster) bool { return true }) != nil {
			t.Fatal("invalid roster")
		}
	}
}
func TestReplayAfterRestart(t *testing.T) {
	old := makeTrial(t)
	_, previous := old.offer(t, e.Host)
	old.ctl.Retire()
	fresh := makeTrial(t)
	_, next := fresh.offer(t, e.Host)
	if _, err := fresh.ctl.Consume(e.Host, previous); err == nil {
		t.Fatal("accepted old possession")
	}
	if _, err := fresh.ctl.Consume(e.Host, next); err != nil {
		t.Fatal(err)
	}
	fresh.now = time.Unix(fresh.roster.End, 0)
	if fresh.ctl.Ready() || !fresh.ctl.Spent(e.Host) {
		t.Fatal("deadline refunded grant")
	}
}

func TestProcessVersion(t *testing.T) {
	const block = "unique identifier info = {\n id = 79\n version = 242\n orig parent version = 18\n}\n"
	for _, bad := range []string{"", "version = 242\n", block + block, "unique identifier info = {\n version = 0\n}\n", "unique identifier info = {\n version = 242\n version = 242\n}\n", "unique identifier info = {\n version = 242\n"} {
		if _, err := e.ProcessVersion(bad); err == nil {
			t.Fatal("unverified version")
		}
	}
	if v, err := e.ProcessVersion(block); v != 242 || err != nil {
		t.Fatal("missing version", v, err)
	}
}
func TestLostExecutionIdentity(t *testing.T) {
	f := makeTrial(t)
	_, proof := f.offer(t, e.Host)
	f.roster.Roles[e.Host].Version++
	if _, err := f.ctl.Consume(e.Host, proof); err == nil {
		t.Fatal("accepted exec replacement")
	}
	f.roster.Roles[e.Host].Version--
	if _, err := f.ctl.Consume(e.Host, proof); err == nil {
		t.Fatal("resurrected")
	}
}

func TestUnexpectedRosterIndicator(t *testing.T) {
	f := makeTrial(t)
	f.roster.Probe = 2
	if e.NewController(f.roster, key(1), func() time.Time { return f.now }, func(e.Roster) bool { return true }) != nil {
		t.Fatal("unknown indicator")
	}
}

func TestRepeatAcknowledgment(t *testing.T) {
	f := makeTrial(t)
	p, proof := f.offer(t, e.Host)
	receipt, err := f.ctl.Consume(e.Host, proof)
	if err != nil {
		t.Fatal(err)
	}
	ack, err := p.Acknowledge(receipt)
	if err != nil || f.ctl.Confirm(e.Host, ack) != nil {
		t.Fatal("valid ACK rejected")
	}
	if f.ctl.Confirm(e.Host, ack) == nil || !f.ctl.Spent(e.Host) {
		t.Fatal("duplicate ACK")
	}
	if _, err := f.ctl.Consume(e.Host, proof); err == nil {
		t.Fatal("reused proof")
	}
}
func TestElapsedDeadline(t *testing.T) {
	f := makeTrial(t)
	f.roster.Start = time.Now().Unix() - 1
	f.roster.End = f.roster.Start + 3
	ok := func(r e.Roster) bool { return r == f.roster }
	c := e.NewController(f.roster, key(1), time.Now, ok)
	p := e.NewParticipant(f.roster, e.Host, key(3), time.Now, ok)
	ch, err := c.Begin(e.Host)
	if err != nil {
		t.Fatal(err)
	}
	proof, err := p.Respond(ch)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := c.Consume(e.Host, proof)
	if err != nil {
		t.Fatal(err)
	}
	ack, err := p.Acknowledge(receipt)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Until(time.Unix(f.roster.End, 0)) + 10*time.Millisecond)
	if c.Confirm(e.Host, ack) == nil || !c.Spent(e.Host) || c.Ready() {
		t.Fatal("accepted after deadline or refunded spend")
	}
}

func TestUncorroboratedRoster(t *testing.T) {
	f := makeTrial(t)
	if f.roster.WellFormed(false) {
		t.Fatal("accepted role-supplied birth")
	}
	for i := range f.roster.Roles {
		f.roster.Roles[i].Born = 0
	}
	if !f.roster.WellFormed(false) || f.roster.WellFormed(true) {
		t.Fatal("missing start accepted")
	}
	f.roster.Grants[0] = f.roster.Grants[1]
	if f.roster.WellFormed(false) {
		t.Fatal("misbound grant")
	}
}
