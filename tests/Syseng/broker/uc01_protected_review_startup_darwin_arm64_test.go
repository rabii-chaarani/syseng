//go:build darwin && arm64

package broker_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/unix"
)

const reviewStartupFlag = "SYSENG_ENABLE_ENGINEER_REVIEW"

type startupRead struct {
	selection records.RecordSelection
	result    *records.ProjectRecordsResult
}

type startupReview struct {
	receipt contracts.ReviewReceipt
	err     error
}

func TestGovernedReviewStartupHydratesOnlyTheAuthenticatedDraft(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "")
	for _, enabled := range []bool{false, true} {
		name := "disabled"
		if enabled {
			name = "enabled"
		}
		t.Run(name, func(t *testing.T) { checkGovernedReviewStartup(t, enabled) })
	}
}

func checkGovernedReviewStartup(t *testing.T, enabled bool) {
	t.Helper()
	t.Setenv(reviewStartupFlag, "1")
	if !enabled {
		if err := os.Unsetenv(reviewStartupFlag); err != nil {
			t.Fatal(err)
		}
	}
	ctx, stop := context.WithTimeout(t.Context(), 8*time.Second)
	defer stop()

	database := filepath.Join(t.TempDir(), "review-records.sqlite")
	local := contracts.AuthenticatedCaller{ProjectId: "startup-a", PrincipalId: "reviewer-a", Role: contracts.CallerRoleEngineer}
	other := contracts.AuthenticatedCaller{ProjectId: "startup-b", PrincipalId: "reviewer-b", Role: contracts.CallerRoleEngineer}
	firstDraft := startupWorkingDraft("draft-a")
	secondDraft := startupWorkingDraft("draft-b")
	seedStartupDrafts(t, ctx, database, local, firstDraft, other, secondDraft)

	h := startGovernedReview(t, ctx, database)
	readOffer := func(identity identityResult, stage string) startupReview {
		h.identities <- identity
		receipt, err := broker.RequestUnixEngineerReview(ctx, h.socket, contracts.ReadReviewOffer{StageName: stage})
		return startupReview{receipt: receipt, err: err}
	}
	if !enabled {
		requireStartupRefusal(t, readOffer(identityResult{caller: local}, "Behaviour"), "channel is unavailable to this peer")
	} else {
		checkEnabledReviewStartup(t, ctx, h, readOffer, local, firstDraft, other, secondDraft)
	}
	select {
	case read := <-h.reads:
		t.Fatalf("unexpected governed Records read: %+v", read.selection)
	default:
	}
	h.stop()
	assertStartupDrafts(t, ctx, database, local, firstDraft, other, secondDraft)
}

func checkEnabledReviewStartup(t *testing.T, ctx context.Context, h startupHarness, readOffer func(identityResult, string) startupReview,
	local contracts.AuthenticatedCaller, firstDraft *records.UC01ReviewLedger, other contracts.AuthenticatedCaller, secondDraft *records.UC01ReviewLedger) {
	t.Helper()
	requireStartupRefusal(t, readOffer(identityResult{err: errors.New("peer not configured")}, "Behaviour"), "peer identity unavailable")
	agent := local
	agent.Role = contracts.CallerRoleAgent
	requireStartupRefusal(t, readOffer(identityResult{caller: agent}, "Behaviour"), "channel is unavailable to this peer")
	select {
	case read := <-h.reads:
		t.Fatalf("refused peer reached Records: %+v", read.selection)
	default:
	}

	review := make(chan startupReview, 1)
	go func() { review <- readOffer(identityResult{caller: local}, "Behaviour") }()
	read := awaitStartup(t, ctx, h.reads)
	assertStartupRead(t, read, local, firstDraft)
	// Keep this real Records reply in flight while the existing Planning entry point uses the same gateway.
	planning := make(chan error, 1)
	admission := &startupPlanningAdmission{Context: ctx, entered: make(chan struct{})}
	go func() {
		got, err := h.gateway.ContinuePlanning(admission, other, contracts.ContinuePlanning{RequestId: "unrelated-planning"})
		if err == nil && (got.RequestId != "unrelated-planning" || got.Outcome != "refused" || got.ReturnedPlan != nil || len(got.Details) != 0) {
			err = fmt.Errorf("Planning received an unrelated response: %+v", got)
		}
		planning <- err
	}()
	awaitStartup(t, ctx, admission.entered)
	close(h.continueFirstRead)
	localReply := requireNoStartupOffer(t, awaitStartup(t, ctx, review))
	planningRead := awaitStartup(t, ctx, h.reads)
	if planningRead.selection.Caller != other || planningRead.selection.RequestId == nil || *planningRead.selection.RequestId != "unrelated-planning" ||
		planningRead.result == nil || planningRead.result.Planning != nil {
		t.Fatalf("Planning read did not retain caller/request scope: %+v", planningRead)
	}
	if err := awaitStartup(t, ctx, planning); err != nil {
		t.Fatal(err)
	}

	otherReply := requireNoStartupOffer(t, readOffer(identityResult{caller: other}, "Behaviour"))
	assertStartupRead(t, awaitStartup(t, ctx, h.reads), other, secondDraft)
	if otherReply.Reason != localReply.Reason {
		t.Fatal("the protected reply exposed a caller-specific draft value")
	}
	missing := requireNoStartupOffer(t, readOffer(identityResult{caller: local}, "Architecture"))
	assertStartupRead(t, awaitStartup(t, ctx, h.reads), local, firstDraft)
	if missing.Reason == localReply.Reason {
		t.Fatal("owner did not distinguish a missing stage from a retained unvalidated draft")
	}
}

type startupPlanningAdmission struct {
	context.Context
	once    sync.Once
	entered chan struct{}
}

func (c *startupPlanningAdmission) Done() <-chan struct{} {
	// The first Done call is made inside the shared gateway admission wait.
	c.once.Do(func() { close(c.entered) })
	return c.Context.Done()
}

func startupWorkingDraft(id string) *records.UC01ReviewLedger {
	return &records.UC01ReviewLedger{
		Working: []contracts.UC01Draft{{
			DraftId:  id,
			Revision: contracts.UC01RevisionBinding{StageName: "Behaviour", RevisionKey: "working-" + id, Fingerprint: fmt.Sprintf("%x", sha256.Sum256([]byte(id)))},
			Slices:   []contracts.UC01ArtifactSlice{{SliceId: id + ".sysml", ModelPart: contracts.UC01ModelPartBehaviour}},
			Inputs:   []contracts.UC01RevisionBinding{},
		}},
		Approved: []records.UC01ApprovedDraft{}, Revalidate: []string{}, CommittedKeys: []string{}, AttemptIds: []string{}, LastValidationSequence: -1,
	}
}

func seedStartupDrafts(t *testing.T, ctx context.Context, path string, first contracts.AuthenticatedCaller, a *records.UC01ReviewLedger,
	second contracts.AuthenticatedCaller, b *records.UC01ReviewLedger) {
	t.Helper()
	err := broker.WithGovernedRecords(ctx, path, func(ctx context.Context, g *gateway.OperationGateway) error {
		for caller, ledger := range map[contracts.AuthenticatedCaller]*records.UC01ReviewLedger{first: a, second: b} {
			select {
			case g.Records.Update <- &records.ProjectRecordUpdate{Caller: caller, Design: ledger}:
			case <-ctx.Done():
				return ctx.Err()
			}
			select {
			case result := <-g.Records.Commit:
				if result == nil || !result.Committed || result.Blocker != nil {
					return fmt.Errorf("working draft rejected: %+v", result)
				}
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func assertStartupDrafts(t *testing.T, ctx context.Context, path string, first contracts.AuthenticatedCaller, a *records.UC01ReviewLedger,
	second contracts.AuthenticatedCaller, b *records.UC01ReviewLedger) {
	t.Helper()
	err := broker.WithGovernedRecords(ctx, path, func(ctx context.Context, g *gateway.OperationGateway) error {
		for caller, expect := range map[contracts.AuthenticatedCaller]*records.UC01ReviewLedger{first: a, second: b} {
			selection := records.RecordSelection{Caller: caller}
			result, err := startupRoundTrip(ctx, g.Records, &selection)
			if err != nil {
				return err
			}
			if err := equalStartupRead(startupRead{selection: selection, result: result}, caller, expect); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func assertStartupRead(t *testing.T, read startupRead, caller contracts.AuthenticatedCaller, expect *records.UC01ReviewLedger) {
	t.Helper()
	if err := equalStartupRead(read, caller, expect); err != nil {
		t.Fatal(err)
	}
}

func equalStartupRead(read startupRead, caller contracts.AuthenticatedCaller, expect *records.UC01ReviewLedger) error {
	if !reflect.DeepEqual(read.selection, records.RecordSelection{Caller: caller}) || read.result == nil || read.result.Design == nil ||
		read.result.Blocker != nil || read.result.CheckedScenarioOffer != nil || read.result.ScenarioAuthority != nil {
		return fmt.Errorf("unexpected governed read or authority: selection=%+v result=%+v", read.selection, read.result)
	}
	actual, err := json.Marshal(read.result.Design)
	if err != nil {
		return err
	}
	expected, err := json.Marshal(expect)
	if err != nil {
		return err
	}
	if !bytes.Equal(actual, expected) {
		return fmt.Errorf("working draft mismatch: got %s, want %s", actual, expected)
	}
	return nil
}

func requireStartupRefusal(t *testing.T, reply startupReview, reason string) {
	t.Helper()
	if reply.err == nil || reply.err.Error() != "engineer review ingress refused: "+reason || reply.receipt.Outcome != "" || reply.receipt.Offer != nil {
		t.Fatalf("wanted protected ingress refusal %q, got %+v", reason, reply)
	}
}

func requireNoStartupOffer(t *testing.T, reply startupReview) contracts.ReviewReceipt {
	t.Helper()
	got := reply.receipt
	if reply.err != nil || got.Outcome != contracts.UC01OutcomeUnavailable || got.Reason == "" ||
		got.Offer != nil || got.ProposedScenario != nil || got.ScenarioOutcome != "" {
		t.Fatalf("wanted typed no-offer receipt without draft or authority, got %+v", reply)
	}
	return got
}

type startupHarness struct {
	socket            string
	identities        chan identityResult
	gateway           *gateway.OperationGateway
	reads             chan startupRead
	continueFirstRead chan struct{}
	stop              func()
}

func startGovernedReview(t *testing.T, ctx context.Context, database string, tx ...dc.ReviewTransaction) startupHarness {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "sx-review-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket := filepath.Join(dir, "b.sock")
	readGate := make(chan struct{})
	reads := make(chan startupRead, 8)
	identities := make(chan identityResult, 1)
	serverCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	gatewayReady := make(chan *gateway.OperationGateway, 1)
	go func() {
		done <- broker.WithGovernedRecords(serverCtx, database, func(ctx context.Context, g *gateway.OperationGateway) error {
			waitRelay := observeStartupRecords(ctx, g, reads, readGate)
			defer waitRelay()
			gatewayReady <- g
			return broker.ServeGovernedReviewUnix(ctx, socket, startupKernelIdentity(identities), g, tx...)
		})
	}()
	stopped := false
	stop := func() {
		if stopped {
			return
		}
		stopped = true
		cancel()
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Errorf("governed broker shutdown returned %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Error("governed review, Records, and Planning did not shut down")
		}
		if _, err := os.Lstat(socket); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("socket remains after governed shutdown: %v", err)
		}
	}
	t.Cleanup(stop)
	g := awaitStartup(t, ctx, gatewayReady)
	waitForSocket(t, ctx, socket)
	return startupHarness{socket: socket, identities: identities, gateway: g, reads: reads, continueFirstRead: readGate, stop: stop}
}

func observeStartupRecords(ctx context.Context, g *gateway.OperationGateway, observed chan<- startupRead, first <-chan struct{}) func() {
	actual := g.Records
	selection := make(chan *records.RecordSelection)
	results := make(chan *records.ProjectRecordsResult)
	g.Records = records.ProjectRecordsPortPeer{Selection: selection, Records: results, Update: actual.Update, Commit: actual.Commit}
	relayCtx, cancel := context.WithCancel(ctx)
	relayDone := make(chan struct{})
	go func() {
		defer close(relayDone)
		for {
			select {
			case selectRecord := <-selection:
				result, err := startupRoundTrip(relayCtx, actual, selectRecord)
				if err != nil {
					return
				}
				select {
				case observed <- startupRead{selection: *selectRecord, result: result}:
				case <-relayCtx.Done():
					return
				}
				select {
				case <-first:
				case <-relayCtx.Done():
					return
				}
				select {
				case results <- result:
				case <-relayCtx.Done():
					return
				}
			case <-relayCtx.Done():
				return
			}
		}
	}()
	return func() {
		cancel()
		<-relayDone
	}
}

func startupRoundTrip(ctx context.Context, port records.ProjectRecordsPortPeer, selection *records.RecordSelection) (*records.ProjectRecordsResult, error) {
	select {
	case port.Selection <- selection:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case result := <-port.Records:
		return result, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func startupKernelIdentity(identities <-chan identityResult) func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error) {
	return func(ctx context.Context, conn *net.UnixConn) (contracts.AuthenticatedCaller, error) {
		raw, err := conn.SyscallConn()
		if err != nil {
			return contracts.AuthenticatedCaller{}, err
		}
		var peerError error
		err = raw.Control(func(fd uintptr) {
			credentials, credentialsErr := unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
			pid, pidErr := unix.GetsockoptInt(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERPID)
			peerError = errors.Join(credentialsErr, pidErr)
			if peerError == nil && (credentials.Uid != uint32(os.Geteuid()) || pid != os.Getpid()) {
				peerError = errors.New("peer does not match the configured test process")
			}
		})
		if err = errors.Join(err, peerError); err != nil {
			return contracts.AuthenticatedCaller{}, err
		}
		select {
		case result := <-identities:
			return result.caller, result.err
		case <-ctx.Done():
			return contracts.AuthenticatedCaller{}, ctx.Err()
		}
	}
}

func awaitStartup[T any](t *testing.T, ctx context.Context, source <-chan T) T {
	t.Helper()
	select {
	case value := <-source:
		return value
	case <-ctx.Done():
		t.Fatal(ctx.Err())
		var zero T
		return zero
	}
}
