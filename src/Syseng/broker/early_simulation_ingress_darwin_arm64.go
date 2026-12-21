package broker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"path/filepath"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// EnableEarlySimulation opts the protected engineer channel into the UC01 operation.
func (handlers *UnixHandlers) EnableEarlySimulation(project string, design brokercontracts.WorkflowDispatchPortPeer) error {
	return handlers.EnableEarlySimulationWithProviders(project, design, gateway.EarlySimulationProviders{})
}

// EnableEarlySimulationWithProviders opts the protected engineer channel into
// the typed gateway service with current Records agreement and model evidence.
func (handlers *UnixHandlers) EnableEarlySimulationWithProviders(project string, design brokercontracts.WorkflowDispatchPortPeer, providers gateway.EarlySimulationProviders) error {
	admission, err := gateway.NewEngineerEarlySimulationWithProviders(project, design, providers)
	if err != nil {
		return err
	}
	handlers.earlySimulation = admission
	legacy := handlers.EngineerWorkflow
	handlers.EngineerWorkflow = func(ctx context.Context, caller contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
		var header struct {
			Operation string `json:"operation"`
		}
		if err := json.Unmarshal(payload, &header); err != nil {
			return nil, err
		}
		if header.Operation != contracts.EarlySimulationOperation {
			if legacy == nil {
				return nil, errors.New("engineer workflow operation is unavailable")
			}
			return legacy(ctx, caller, payload)
		}
		reply, err := admission.Dispatch(ctx, payload)
		if err != nil {
			return nil, err
		}
		return json.Marshal(reply)
	}
	return nil
}

// RequestUnixEarlySimulation sends the typed engineer operation over the protected Unix endpoint.
func RequestUnixEarlySimulation(ctx context.Context, socket string, request contracts.RequestEarlySimulation) (_ contracts.EarlySimulationReply, err error) {
	if ctx == nil {
		return contracts.EarlySimulationReply{}, errors.New("early simulation requires a context")
	}
	mayHaveSubmitted := false
	defer func() {
		if err == nil {
			return
		}
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		if mayHaveSubmitted {
			err = fmt.Errorf("early simulation outcome is unknown: %w", err)
		}
	}()
	if !filepath.IsAbs(socket) {
		return contracts.EarlySimulationReply{}, errors.New("early simulation requires an absolute broker socket path")
	}
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "unix", socket)
	if err != nil {
		return contracts.EarlySimulationReply{}, err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	payload, err := json.Marshal(contracts.EarlySimulationEnvelope{Operation: contracts.EarlySimulationOperation, Request: request})
	if err != nil {
		return contracts.EarlySimulationReply{}, err
	}
	mayHaveSubmitted = true
	if err := json.NewEncoder(conn).Encode(unixRequest{Channel: "engineer.workflow", Payload: payload}); err != nil {
		return contracts.EarlySimulationReply{}, err
	}
	var response unixReply
	if err := json.NewDecoder(conn).Decode(&response); err != nil {
		return contracts.EarlySimulationReply{}, err
	}
	switch response.Error {
	case "":
	case "invalid Unix request", "peer identity unavailable", "channel is unavailable to this peer":
		mayHaveSubmitted = false
		return contracts.EarlySimulationReply{}, fmt.Errorf("early simulation ingress refused: %s", response.Error)
	default:
		return contracts.EarlySimulationReply{}, errors.New(response.Error)
	}
	var reply contracts.EarlySimulationReply
	if err := json.Unmarshal(response.Payload, &reply); err != nil {
		return contracts.EarlySimulationReply{}, err
	}
	if reply.Target.AttemptId == "" || reply.Target.Revision != request.Revision || reply.Target.ScenarioId != request.ScenarioId {
		return contracts.EarlySimulationReply{}, errors.New("early simulation reply does not match the requested selection")
	}
	return reply, nil
}
