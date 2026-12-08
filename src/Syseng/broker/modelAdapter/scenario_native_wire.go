package modeladapter

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strconv"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// ScenarioWorker supervises one trusted, confined native child. It sends launch
// and relays cancel on context cancellation. It bounds the evidence stream,
// verifies the launched image and cleans up the process tree before returning.
// It joins exactly one collect call on launch. A verified natural close
// succeeds even if cancellation arrived after the native terminal outcome.
// Forced or unverified closure returns an error.
type ScenarioWorker interface {
	RunScenario(ctx context.Context, launch, cancel []byte, collect func(io.Reader) error) error
}

// ScenarioLaunchRefusal is a supervisor's affirmative denial before starting a child.
type ScenarioLaunchRefusal struct {
	Reason string
}

func (refusal *ScenarioLaunchRefusal) Error() string {
	return refusal.Reason
}

type nativeScenarioBinding struct {
	Exchange          contracts.EvidenceExchange `json:"exchange"`
	PreparedBindingID string                     `json:"preparedBindingId"`
	ModelDigest       string                     `json:"modelDigest"`
	Scenario          string                     `json:"scenario"`
}

type nativeScenarioCommand struct {
	Kind      string                         `json:"kind"`
	Binding   nativeScenarioBinding          `json:"binding"`
	Sources   json.RawMessage                `json:"sources,omitempty"`
	Inputs    *[]nativeScenarioInput         `json:"inputs,omitempty"`
	Selection *contracts.BoundModelSelection `json:"selection,omitempty"`
}

type nativeScenarioInput struct {
	Feature      string         `json:"feature"`
	DeclaredType string         `json:"declaredType"`
	Value        map[string]any `json:"value"`
}

func nativeScenarioCommands(call contracts.ModelEvidenceCall, prepared preparedScenario) (nativeScenarioBinding, []byte, []byte, error) {
	hash := sha256.Sum256(prepared.sources)
	binding := nativeScenarioBinding{
		Exchange: *call.Exchange, PreparedBindingID: *call.PreparedBindingId,
		ModelDigest: hex.EncodeToString(hash[:]), Scenario: prepared.scenario,
	}
	inputs := make([]nativeScenarioInput, 0, len(prepared.inputs))
	for _, input := range prepared.inputs {
		value, err := nativeScenarioInputValue(input.value)
		if err != nil {
			return binding, nil, nil, err
		}
		inputs = append(inputs, nativeScenarioInput{Feature: input.name, DeclaredType: input.typeName, Value: value})
	}
	selection := contracts.BoundModelSelection{Scope: call.Scope, ModelEntry: call.ModelEntry}
	launch, err := json.Marshal(nativeScenarioCommand{
		Kind: "launch", Binding: binding, Sources: prepared.sources, Inputs: &inputs, Selection: &selection,
	})
	if err != nil {
		return binding, nil, nil, err
	}
	cancel, err := json.Marshal(nativeScenarioCommand{Kind: "cancel", Binding: binding})
	return binding, append(launch, '\n'), append(cancel, '\n'), err
}

func nativeScenarioInputValue(value any) (map[string]any, error) {
	switch actual := value.(type) {
	case int64:
		return map[string]any{"intValue": strconv.FormatInt(actual, 10)}, nil
	case float64:
		return map[string]any{"realValue": actual}, nil
	case string:
		return map[string]any{"stringValue": actual}, nil
	case bool:
		return map[string]any{"boolValue": actual}, nil
	default:
		return nil, errors.New("prepared scenario input has no native encoding")
	}
}
