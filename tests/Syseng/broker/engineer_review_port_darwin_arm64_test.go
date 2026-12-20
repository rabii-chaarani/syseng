//go:build darwin && arm64

package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	designcontrolcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type engineerReviewHandlerBinder interface {
	SetEngineerReviewHandler(func(context.Context, contracts.AuthenticatedCaller, contracts.ReviewCommand) (contracts.ReviewReceipt, error))
}

type engineerReviewObservation struct {
	ctx     context.Context
	caller  contracts.AuthenticatedCaller
	command contracts.ReviewCommand
}

func TestDarwinEngineerReviewEndpointUsesOptInTypedPeer(t *testing.T) {
	var peerCalls atomic.Int32
	observed := make(chan engineerReviewObservation, 3)
	peer := func(ctx context.Context, caller contracts.AuthenticatedCaller, command contracts.ReviewCommand) (contracts.ReviewReceipt, error) {
		peerCalls.Add(1)
		observed <- engineerReviewObservation{ctx: ctx, caller: caller, command: command}
		return contracts.ReviewReceipt{Outcome: contracts.UC01OutcomeAccepted, Reason: "typed peer: " + command.ModelType()}, nil
	}
	bind := func(handlers *broker.UnixHandlers) bool {
		binder, ok := any(handlers).(engineerReviewHandlerBinder)
		if ok {
			binder.SetEngineerReviewHandler(peer)
		}
		return ok
	}
	startServer := func(t *testing.T, handlers broker.UnixHandlers) (context.Context, string, chan<- identityResult) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		dir, err := os.MkdirTemp("/tmp", "er-")
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		socketPath := filepath.Join(dir, "b.sock")
		if len(socketPath) >= 100 {
			cancel()
			_ = os.RemoveAll(dir)
			t.Fatalf("temporary socket path is too long for Darwin: %q", socketPath)
		}
		identities := make(chan identityResult, 1)
		resolve := func(ctx context.Context, _ *net.UnixConn) (contracts.AuthenticatedCaller, error) {
			select {
			case result := <-identities:
				return result.caller, result.err
			case <-ctx.Done():
				return contracts.AuthenticatedCaller{}, ctx.Err()
			}
		}
		serverCtx, stopServer := context.WithCancel(ctx)
		serverDone := make(chan error, 1)
		go func() { serverDone <- broker.ServeUnix(serverCtx, socketPath, resolve, handlers) }()
		t.Cleanup(func() {
			stopServer()
			select {
			case err := <-serverDone:
				if err != nil && !errors.Is(err, context.Canceled) {
					t.Errorf("Unix broker stopped with error: %v", err)
				}
			case <-time.After(time.Second):
				t.Error("Unix broker did not stop after cancellation")
			}
			cancel()
			_ = os.RemoveAll(dir)
		})
		waitForSocket(t, ctx, socketPath)
		return ctx, socketPath, identities
	}

	engineer := contracts.AuthenticatedCaller{PrincipalId: "engineer-17", ProjectId: "project-a", Role: contracts.CallerRoleEngineer}
	validOffer := json.RawMessage(`{"operation":"offer","request":{"stageName":"requirements"}}`)

	t.Run("flag off denies typed route after opt-in attempt", func(t *testing.T) {
		t.Setenv("SYSENG_ENABLE_ENGINEER_REVIEW", "")
		handlers := broker.UnixHandlers{}
		bind(&handlers)
		ctx, socketPath, identities := startServer(t, handlers)
		identities <- identityResult{caller: engineer}
		reply := exchangeIPC(t, ctx, socketPath, ipcEngineerReview, validOffer)
		if reply.Error != "channel is unavailable to this peer" {
			t.Fatalf("default-off typed review reply error = %q, want unavailable", reply.Error)
		}
		if got := peerCalls.Load(); got != 0 {
			t.Fatalf("default-off typed peer calls = %d, want 0", got)
		}
	})

	t.Run("authorized typed commands reach the controlled peer", func(t *testing.T) {
		t.Setenv("SYSENG_ENABLE_ENGINEER_REVIEW", "1")
		handlers := broker.UnixHandlers{}
		bound := bind(&handlers)
		ctx, socketPath, identities := startServer(t, handlers)
		commands := []struct {
			name    string
			payload json.RawMessage
			want    contracts.ReviewCommand
		}{
			{name: "offer", payload: validOffer, want: contracts.ReadReviewOffer{StageName: "requirements"}},
			{
				name:    "decide",
				payload: json.RawMessage(`{"operation":"decide","request":{"offerId":"offer-7","draftId":"draft-2","choice":"approve"}}`),
				want:    contracts.DecideReviewOffer{OfferId: "offer-7", DraftId: "draft-2", Choice: designcontrolcontracts.UC01DecisionApprove},
			},
			{
				name:    "reopen",
				payload: json.RawMessage(`{"operation":"reopen","request":{"approvedRevision":{"stageName":"requirements","revisionKey":"revision-3","fingerprint":"sha256:abc"}}}`),
				want:    contracts.ReopenApprovedStage{ApprovedRevision: contracts.UC01RevisionBinding{StageName: "requirements", RevisionKey: "revision-3", Fingerprint: "sha256:abc"}},
			},
		}

		for _, tc := range []struct {
			name    string
			caller  contracts.AuthenticatedCaller
			err     error
			payload json.RawMessage
		}{
			{name: "unknown operation", caller: engineer, payload: json.RawMessage(`{"operation":"approve","request":{}}`)},
			{name: "missing request", caller: engineer, payload: json.RawMessage(`{"operation":"offer"}`)},
			{name: "invalid request type", caller: engineer, payload: json.RawMessage(`{"operation":"offer","request":{"stageName":12}}`)},
			{name: "caller fields are not request authority", caller: engineer, payload: json.RawMessage(`{"operation":"offer","request":{"stageName":"requirements","caller":{"principalId":"forged","projectId":"other","role":"engineer"}}}`)},
			{name: "wrong role", caller: contracts.AuthenticatedCaller{PrincipalId: "host-agent", ProjectId: "project-a", Role: contracts.CallerRoleAgent}, payload: validOffer},
			{name: "unauthenticated peer", err: errors.New("unrecognized peer identity"), payload: validOffer},
		} {
			t.Run(tc.name, func(t *testing.T) {
				before := peerCalls.Load()
				identities <- identityResult{caller: tc.caller, err: tc.err}
				reply := exchangeIPC(t, ctx, socketPath, ipcEngineerReview, tc.payload)
				if reply.Error == "" {
					t.Fatalf("%s request was not refused", tc.name)
				}
				if got := peerCalls.Load(); got != before {
					t.Errorf("%s request invoked typed peer: before %d, after %d", tc.name, before, got)
				}
			})
		}

		for _, tc := range commands {
			t.Run(tc.name, func(t *testing.T) {
				identities <- identityResult{caller: engineer}
				reply := exchangeIPC(t, ctx, socketPath, ipcEngineerReview, tc.payload)
				if reply.Error != "" {
					if !bound {
						if got := peerCalls.Load(); got != 0 {
							t.Fatalf("typed review route returned %q after %d peer calls; want unavailable and zero peer calls", reply.Error, got)
						}
						t.Fatalf("typed review route unavailable at real ServeUnix socket before Green: %s; typed peer calls=0", reply.Error)
					}
					t.Fatalf("authorized %s request was refused: %s", tc.name, reply.Error)
				}
				var got contracts.ReviewReceipt
				if err := json.Unmarshal(reply.Payload, &got); err != nil {
					t.Fatalf("decode typed review receipt: %v", err)
				}
				wantReceipt := contracts.ReviewReceipt{Outcome: contracts.UC01OutcomeAccepted, Reason: "typed peer: " + tc.want.ModelType()}
				if !reflect.DeepEqual(got, wantReceipt) {
					t.Errorf("typed review receipt = %#v, want %#v", got, wantReceipt)
				}
				select {
				case call := <-observed:
					if call.ctx == nil || call.ctx.Err() != nil {
						t.Errorf("typed peer context = %v, want active request context", call.ctx)
					}
					if !reflect.DeepEqual(call.caller, engineer) {
						t.Errorf("typed peer caller = %#v, want trusted caller %#v", call.caller, engineer)
					}
					if !reflect.DeepEqual(call.command, tc.want) {
						t.Errorf("typed peer command = %#v, want %#v", call.command, tc.want)
					}
				case <-time.After(time.Second):
					t.Fatal("typed review peer was not called")
				}
			})
		}
	})
}
