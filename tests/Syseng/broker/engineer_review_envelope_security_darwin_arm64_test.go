//go:build darwin && arm64

package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestDarwinEngineerReviewRejectsAmbiguousEnvelopeBeforeDispatch(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ENGINEER_REVIEW", "1")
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
	var rawCalls, typedCalls atomic.Int32
	handlers := broker.UnixHandlers{
		EngineerReview: func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error) {
			rawCalls.Add(1)
			return json.RawMessage(`{"raw":true}`), nil
		},
	}
	binder, ok := any(&handlers).(engineerReviewHandlerBinder)
	if !ok {
		cancel()
		_ = os.RemoveAll(dir)
		t.Fatal("typed engineer.review binder is unavailable")
	}
	binder.SetEngineerReviewHandler(func(context.Context, contracts.AuthenticatedCaller, contracts.ReviewCommand) (contracts.ReviewReceipt, error) {
		typedCalls.Add(1)
		return contracts.ReviewReceipt{Outcome: contracts.UC01OutcomeAccepted, Reason: "unexpected dispatch"}, nil
	})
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

	engineer := contracts.AuthenticatedCaller{PrincipalId: "engineer-17", ProjectId: "project-a", Role: contracts.CallerRoleEngineer}
	for _, tc := range []struct {
		name    string
		payload json.RawMessage
	}{
		{name: "duplicate request cannot hide earlier caller field", payload: json.RawMessage(`{"operation":"offer","request":{"stageName":"requirements","caller":{"principalId":"forged","projectId":"other","role":"engineer"}},"request":{"stageName":"requirements"}}`)},
		{name: "duplicate operation refused", payload: json.RawMessage(`{"operation":"offer","operation":"offer","request":{"stageName":"requirements"}}`)},
		{name: "case-folded envelope refused", payload: json.RawMessage(`{"Operation":"offer","Request":{"stageName":"requirements"}}`)},
		{name: "case-folded offer field refused", payload: json.RawMessage(`{"operation":"offer","request":{"StageName":"requirements"}}`)},
		{name: "duplicate decide choice refused", payload: json.RawMessage(`{"operation":"decide","request":{"offerId":"offer-7","draftId":"draft-2","choice":"withhold","choice":"approve"}}`)},
		{name: "case-folded decide choice refused", payload: json.RawMessage(`{"operation":"decide","request":{"offerId":"offer-7","draftId":"draft-2","Choice":"approve"}}`)},
		{name: "duplicate approved revision key refused", payload: json.RawMessage(`{"operation":"reopen","request":{"approvedRevision":{"stageName":"requirements","revisionKey":"revision-current","revisionKey":"revision-stale","fingerprint":"sha256:abc"}}}`)},
		{name: "case-folded approved revision key refused", payload: json.RawMessage(`{"operation":"reopen","request":{"approvedRevision":{"stageName":"requirements","revisionKey":"revision-current","RevisionKey":"revision-stale","fingerprint":"sha256:abc"}}}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			identities <- identityResult{caller: engineer}
			reply := exchangeIPC(t, ctx, socketPath, ipcEngineerReview, tc.payload)
			if reply.Error == "" {
				t.Fatal("ambiguous envelope was accepted")
			}
			if got := typedCalls.Load(); got != 0 {
				t.Errorf("ambiguous envelope invoked typed peer %d times", got)
			}
			if got := rawCalls.Load(); got != 0 {
				t.Errorf("ambiguous envelope fell through to raw handler %d times", got)
			}
		})
	}
}
