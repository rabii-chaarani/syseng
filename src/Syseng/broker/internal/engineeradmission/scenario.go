package engineeradmission

import (
	"bytes"
	"context"
	json "encoding/json/v2"
	"errors"
	"strings"
	"sync/atomic"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type scenarioWitnessKey struct{}

type scenarioWitness struct {
	lifetime context.Context
	source   *ingress
	request  contracts.ExerciseScenario
	used     atomic.Bool
}

func BindScenario(parent context.Context, caller contracts.AuthenticatedCaller, payload []byte) (context.Context, context.CancelFunc, error) {
	if parent == nil || parent.Err() != nil || caller.Role != contracts.CallerRoleEngineer ||
		strings.TrimSpace(caller.PrincipalId) == "" || strings.TrimSpace(caller.ProjectId) == "" {
		return nil, nil, errors.New("UC08 requires a live authenticated engineer workflow")
	}
	source, ok := parent.Value(ingressKey{}).(*ingress)
	if !ok || source == nil || source.caller != caller || !bytes.Equal(payload, source.payload) ||
		!source.consumed.CompareAndSwap(false, true) {
		return nil, nil, errors.New("UC08 requires verified engineer workflow ingress")
	}
	var request contracts.ExerciseScenario
	if json.Unmarshal(source.payload, &request, json.RejectUnknownMembers(true)) != nil ||
		strings.TrimSpace(request.ModelKey) == "" || strings.TrimSpace(request.ScenarioKey) == "" {
		return nil, nil, errors.New("UC08 requires one typed ExerciseScenario request")
	}
	lifetime, cancel := context.WithCancel(parent)
	witness := &scenarioWitness{lifetime: lifetime, source: source, request: request}
	return context.WithValue(lifetime, scenarioWitnessKey{}, witness), cancel, nil
}

func ConsumeScenario(ctx context.Context, payload []byte) (contracts.AuthenticatedCaller, contracts.ExerciseScenario, error) {
	if ctx == nil {
		return contracts.AuthenticatedCaller{}, contracts.ExerciseScenario{}, errors.New("UC08 admission context is unavailable")
	}
	witness, ok := ctx.Value(scenarioWitnessKey{}).(*scenarioWitness)
	if !ok || witness == nil || ctx.Err() != nil || witness.lifetime.Err() != nil ||
		!bytes.Equal(witness.source.payload, payload) || !witness.used.CompareAndSwap(false, true) {
		return contracts.AuthenticatedCaller{}, contracts.ExerciseScenario{}, errors.New("UC08 admission has no matching live request witness")
	}
	return witness.source.caller, witness.request, nil
}
