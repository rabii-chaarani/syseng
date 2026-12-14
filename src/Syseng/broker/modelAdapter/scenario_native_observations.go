package modeladapter

import (
	"bufio"
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type nativeScenarioFrame struct {
	Binding     nativeScenarioBinding      `json:"binding"`
	Sequence    int                        `json:"sequence"`
	Kind        string                     `json:"kind"`
	Observation *nativeScenarioObservation `json:"observation"`
	Reason      *string                    `json:"reason"`
}

type nativeScenarioObservation struct {
	Kind        string          `json:"kind"`
	Element     string          `json:"element"`
	Performance string          `json:"performance"`
	SourceState string          `json:"sourceState"`
	TargetState string          `json:"targetState"`
	Value       json.RawMessage `json:"value"`
}

func readNativeScenarioExecution(stdout io.Reader, scope contracts.EvidenceScope, binding nativeScenarioBinding) (contracts.ModelEvidenceResult, error) {
	reader := bufio.NewReader(stdout)
	observations := contracts.RunObservations{}
	admitted := false
	for sequence := 1; ; sequence++ {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return contracts.ModelEvidenceResult{}, fmt.Errorf("native scenario evidence ended before a complete terminal frame: %w", err)
		}
		var frame nativeScenarioFrame
		decoder := json.NewDecoder(bytes.NewReader(line))
		decoder.DisallowUnknownFields()
		if err = decoder.Decode(&frame); !jsontext.Value(line).IsValid() || err != nil || decoder.Decode(new(any)) != io.EOF ||
			frame.Binding != binding || frame.Sequence != sequence {
			return contracts.ModelEvidenceResult{}, errors.New("native scenario evidence has invalid framing or correlation")
		}
		switch frame.Kind {
		case "admitted":
			if sequence != 1 || frame.Reason != nil || frame.Observation != nil {
				return contracts.ModelEvidenceResult{}, errors.New("invalid native scenario admission")
			}
			admitted = true
		case "observed":
			if !admitted || frame.Reason != nil || frame.Observation == nil {
				return contracts.ModelEvidenceResult{}, errors.New("invalid native scenario observation frame")
			}
			if err := appendNativeObservation(&observations, *frame.Observation); err != nil {
				return contracts.ModelEvidenceResult{}, err
			}
		default:
			result, err := nativeTerminalResult(scope, frame, admitted, observations)
			if err != nil {
				return contracts.ModelEvidenceResult{}, err
			}
			if _, err := reader.ReadByte(); err != io.EOF {
				return contracts.ModelEvidenceResult{}, errors.New("native scenario evidence did not close after its terminal frame")
			}
			return result, nil
		}
	}
}

func nativeTerminalResult(scope contracts.EvidenceScope, frame nativeScenarioFrame, admitted bool, observations contracts.RunObservations) (contracts.ModelEvidenceResult, error) {
	result := contracts.ModelEvidenceResult{Scope: scope}
	reasonPresent := frame.Reason != nil && strings.TrimSpace(*frame.Reason) != ""
	if frame.Observation == nil {
		switch {
		case frame.Kind == "notStarted" && !admitted && frame.Sequence == 1 && reasonPresent:
			result.ScenarioExecutionStatus = contracts.ScenarioExecutionStatusNotStarted
			result.Blocker = frame.Reason
			return result, nil
		case frame.Kind == "completed" && admitted && frame.Reason == nil:
			result.ScenarioExecutionStatus = contracts.ScenarioExecutionStatusCompleted
			result.Observations = &observations
			return result, nil
		case frame.Kind == "interrupted" && admitted && reasonPresent:
			result.ScenarioExecutionStatus = contracts.ScenarioExecutionStatusInterrupted
			result.Blocker = frame.Reason
			result.Observations = &observations
			return result, nil
		}
	}
	return contracts.ModelEvidenceResult{}, errors.New("native scenario has no valid terminal evidence")
}

func appendNativeObservation(result *contracts.RunObservations, observation nativeScenarioObservation) error {
	if strings.TrimSpace(observation.Element) == "" || strings.TrimSpace(observation.Performance) == "" {
		return errors.New("native observation has no canonical identity")
	}
	if observation.Kind == "stateTransition" {
		if observation.SourceState == "" || observation.TargetState == "" || observation.Value != nil {
			return errors.New("native state transition has incomplete evidence")
		}
		result.StateChanges = append(result.StateChanges, observation.SourceState+" -> "+observation.TargetState)
		return nil
	}
	if observation.SourceState != "" || observation.TargetState != "" {
		return errors.New("non-transition observation contains state endpoints")
	}
	if observation.Kind == "assignment" || observation.Kind == "output" {
		value, err := displayNativeScenarioValue(observation.Value)
		if err != nil {
			return err
		}
		entry := observation.Element + " = " + value
		if observation.Kind == "assignment" {
			result.StateChanges = append(result.StateChanges, entry)
		} else {
			result.Outputs = append(result.Outputs, entry)
		}
		return nil
	}
	if observation.Value != nil {
		return errors.New("native observation has an unexpected value")
	}
	switch observation.Kind {
	case "actionEntry":
		result.ActionOrder = append(result.ActionOrder, observation.Element)
	case "stateEnter":
		result.StateChanges = append(result.StateChanges, "enter "+observation.Element)
	case "stateExit":
		result.StateChanges = append(result.StateChanges, "exit "+observation.Element)
	case "send", "accept":
		// These native evidence frames carry no action, state or output change.
	default:
		return errors.New("unrecognized native observation kind")
	}
	return nil
}
