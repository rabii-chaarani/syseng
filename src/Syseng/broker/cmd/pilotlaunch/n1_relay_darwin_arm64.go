//go:build syseng_codebasegraph && cgo

package main

import (
	"context"
	"io"

	host "github.com/rabii-chaarani/syseng/src/Syseng/agentHostProfile"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func n1Dispatch(spec first.InstallSpec, id any, request api.AgentCall) (api.AgentDispatch, error) {
	call, ok := request.(api.DesignCall)
	if !ok || !observationwire.NativeDraftEnabled() || call.Draft != nil && call.Draft.StageName != "Needs" {
		return api.AgentDispatch{}, first.ErrUnverified
	}
	attempt, err := observationwire.ScopeSessionRequestID(first.Digest(spec.Bytes()), id)
	if err != nil {
		return api.AgentDispatch{}, err
	}
	fp, err := observationwire.NativeDesignFingerprint(call)
	if err != nil {
		return api.AgentDispatch{}, err
	}
	a := api.AgentAttempt{Caller: spec.Caller, ProfileId: spec.Profile, AttemptId: attempt, Operation: observationwire.DesignOperation, ActualRoute: observationwire.DesignOperation, RequestFingerprint: &fp}
	return api.AgentDispatch{Attempt: a, Request: call}, nil
}

func relayN1(ctx context.Context, bridge, adapter io.ReadWriteCloser, spec first.InstallSpec, observe func(context.Context, api.AgentAttempt) error) error {
	if !observationwire.NativeDraftEnabled() || observe == nil {
		return first.ErrUnverified
	}
	return host.RelayMCP(ctx, bridge, bridge, adapter, adapter, func(ctx context.Context, frame host.MCPToolCallObservation) error {
		if frame.Tool != observationwire.DesignOperation {
			return first.ErrUnverified
		}
		captured, err := host.CaptureNativeToolCall(frame)
		if err != nil {
			return err
		}
		call, err := observationwire.DecodeCatalogCall(captured.Operation, captured.Arguments)
		if err != nil {
			return err
		}
		d, err := n1Dispatch(spec, captured.RequestID, call)
		if err != nil {
			return err
		}
		return observe(ctx, d.Attempt)
	})
}
