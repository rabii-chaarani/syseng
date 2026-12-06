//go:build (arm64 && darwin) || (amd64 && windows)

package broker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	engineeradmission "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type nativeIPCHandler func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error)

type nativeIPCHandlers struct {
	AgentDispatch    nativeIPCHandler
	HostObservation  nativeIPCHandler
	EngineerWorkflow nativeIPCHandler
	EngineerReview   nativeIPCHandler
}

type nativeIPCRequest struct {
	Channel string          `json:"channel"`
	Payload json.RawMessage `json:"payload"`
}

type nativeIPCReply struct {
	Payload json.RawMessage `json:"payload,omitempty"`
	Error   string          `json:"error,omitempty"`
}

// NewEngineerUC06WorkflowHandler opts this protected channel into the fixed catalogued UC06 request.
func NewEngineerUC06WorkflowHandler(admit func(context.Context, json.RawMessage) (contracts.InvestigationReply, error)) func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error) {
	return func(ctx context.Context, caller contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
		if admit == nil {
			return nil, errors.New("UC06 admission handler is nil")
		}
		requestCtx, endRequest, err := engineeradmission.BindInvestigation(ctx, caller, payload)
		if err != nil {
			return nil, err
		}
		defer endRequest()
		reply, err := admit(requestCtx, payload)
		if err != nil {
			return nil, err
		}
		encoded, err := json.Marshal(reply)
		if err != nil {
			return nil, fmt.Errorf("encode UC06 investigation reply: %w", err)
		}
		return encoded, nil
	}
}

func serveNativeRequest(
	ctx context.Context,
	conn io.ReadWriter,
	invalidRequest string,
	resolve func(context.Context) (contracts.AuthenticatedCaller, context.Context, error),
	watch func(context.Context, string) (context.Context, func(), error),
	handlers nativeIPCHandlers,
) {
	send := json.NewEncoder(conn)
	dec := json.NewDecoder(conn)
	dec.DisallowUnknownFields()
	var request nativeIPCRequest
	if err := dec.Decode(&request); err != nil || len(request.Payload) == 0 {
		_ = send.Encode(nativeIPCReply{Error: invalidRequest})
		return
	}
	caller, grant, err := resolve(ctx)
	if err != nil || caller.PrincipalId == "" || caller.ProjectId == "" || (grant != nil && grant.Err() != nil) {
		_ = send.Encode(nativeIPCReply{Error: "peer identity unavailable"})
		return
	}
	handler, requiredRole := handlers.forChannel(request.Channel)
	if handler == nil || caller.Role != requiredRole {
		_ = send.Encode(nativeIPCReply{Error: "channel is unavailable to this peer"})
		return
	}
	if ctx.Err() != nil {
		return
	}
	if grant != nil {
		live, cancel := context.WithCancel(ctx)
		stop := context.AfterFunc(grant, cancel)
		defer cancel()
		defer stop()
		if grant.Err() != nil {
			_ = send.Encode(nativeIPCReply{Error: "peer identity unavailable"})
			return
		}
		ctx = live
	}
	if request.Channel == "engineer.workflow" {
		verified, retire := engineeradmission.WithVerifiedIngress(ctx, caller, request.Payload)
		defer retire()
		ctx = verified
	}
	requestCtx, stopWatching, err := watch(ctx, request.Channel)
	if err != nil {
		_ = send.Encode(nativeIPCReply{Error: "channel did not return a valid reply"})
		return
	}
	defer stopWatching()
	if requestCtx.Err() != nil {
		return
	}
	payload, err := handler(requestCtx, caller, request.Payload)
	if err != nil || !json.Valid(payload) {
		_ = send.Encode(nativeIPCReply{Error: "channel did not return a valid reply"})
		return
	}
	_ = send.Encode(nativeIPCReply{Payload: payload})
}

func (handlers nativeIPCHandlers) forChannel(channel string) (nativeIPCHandler, contracts.CallerRole) {
	switch channel {
	case "agent.dispatch":
		return handlers.AgentDispatch, contracts.CallerRoleAgent
	case "host.observation":
		return handlers.HostObservation, contracts.CallerRoleAgent
	case "engineer.workflow":
		return handlers.EngineerWorkflow, contracts.CallerRoleEngineer
	case "engineer.review":
		return handlers.EngineerReview, contracts.CallerRoleEngineer
	default:
		return nil, ""
	}
}
