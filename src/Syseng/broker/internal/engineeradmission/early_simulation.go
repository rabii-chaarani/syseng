package engineeradmission

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ConsumeEarlySimulation admits one exact delivery from the protected workflow channel.
func ConsumeEarlySimulation(ctx context.Context, payload []byte) (contracts.AuthenticatedCaller, contracts.RequestEarlySimulation, error) {
	if err := ctx.Err(); err != nil {
		return contracts.AuthenticatedCaller{}, contracts.RequestEarlySimulation{}, err
	}
	source, ok := ctx.Value(ingressKey{}).(*ingress)
	if !ok || source.caller.Role != contracts.CallerRoleEngineer ||
		!bytes.Equal(source.payload, payload) || !source.consumed.CompareAndSwap(false, true) {
		return contracts.AuthenticatedCaller{}, contracts.RequestEarlySimulation{}, errors.New("early simulation requires a fresh verified engineer delivery")
	}
	var envelope contracts.EarlySimulationEnvelope
	decoder := json.NewDecoder(bytes.NewReader(source.payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&envelope); err != nil || envelope.Operation != contracts.EarlySimulationOperation ||
		!envelope.Request.HasSelection() || decoder.Decode(new(any)) != io.EOF {
		return contracts.AuthenticatedCaller{}, contracts.RequestEarlySimulation{}, errors.New("invalid early simulation request")
	}
	return source.caller, envelope.Request, nil
}
