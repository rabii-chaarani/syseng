package modeladapter_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	identity "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type scenarioWorkerControl func(context.Context, []byte, []byte, func(io.Reader) error) error

func (run scenarioWorkerControl) RunScenario(ctx context.Context, launch, cancel []byte, collect func(io.Reader) error) error {
	return run(ctx, launch, cancel, collect)
}

func TestScenarioEvidenceRequiresOneCorrelatedTerminalStream(t *testing.T) {
	const entry = "model/system_model.sysml"
	scope := contracts.EvidenceScope{ProjectId: "scenario-project", SnapshotId: "execution-snapshot"}
	caller := identity.AuthenticatedCaller{
		PrincipalId: "engineer-8", ProjectId: scope.ProjectId, Role: identity.CallerRoleEngineer,
	}
	for _, test := range []struct {
		name         string
		frames       []map[string]any
		beforeLaunch error
		afterRead    error
		suffix       string
		invalidUTF8  bool
		expected     contracts.ScenarioExecutionStatus
		wantActions  bool
	}{
		{
			name: "explicit-refusal", expected: contracts.ScenarioExecutionStatusNotStarted,
			frames: []map[string]any{{"kind": "notStarted", "reason": "native refusal"}},
		},
		{
			name: "affirmative-supervisor-refusal", expected: contracts.ScenarioExecutionStatusNotStarted,
			beforeLaunch: fmt.Errorf("worker policy check: %w", &modeladapter.ScenarioLaunchRefusal{Reason: "provider identity refused"}),
		},
		{
			name: "forced-closure-after-terminal", expected: contracts.ScenarioExecutionStatusUnestablished,
			frames:    []map[string]any{{"kind": "admitted"}, {"kind": "completed"}},
			afterRead: errors.New("supervisor forced the closed stream"),
		},
		{
			name: "interrupted-without-progress", expected: contracts.ScenarioExecutionStatusInterrupted,
			frames: []map[string]any{{"kind": "admitted"}, {"kind": "interrupted", "reason": "native stop"}},
		},
		{
			name: "interrupted-prefix", expected: contracts.ScenarioExecutionStatusInterrupted, wantActions: true,
			frames: []map[string]any{
				{"kind": "admitted"},
				{"kind": "observed", "observation": map[string]any{
					"kind": "actionEntry", "element": "ScenarioExecutionFixture::Drive::readFirst", "performance": "1",
				}},
				{"kind": "interrupted", "reason": "native stop"},
			},
		},
		{
			name: "unproven-terminal", expected: contracts.ScenarioExecutionStatusUnestablished,
			frames: []map[string]any{{"kind": "admitted"}},
		},
		{
			name: "trailing-data", expected: contracts.ScenarioExecutionStatusUnestablished, suffix: " ",
			frames: []map[string]any{{"kind": "admitted"}, {"kind": "completed"}},
		},
		{
			name: "malformed-typed-value", expected: contracts.ScenarioExecutionStatusUnestablished,
			frames: []map[string]any{
				{"kind": "admitted"},
				{"kind": "observed", "observation": map[string]any{
					"kind": "output", "element": "ScenarioExecutionFixture::Drive::combined",
					"performance": "1", "value": map[string]any{"sequence": "invalid"},
				}},
				{"kind": "completed"},
			},
		},
		{
			name: "unset-nested-value", expected: contracts.ScenarioExecutionStatusUnestablished,
			frames: []map[string]any{
				{"kind": "admitted"},
				{"kind": "observed", "observation": map[string]any{
					"kind": "output", "element": "ScenarioExecutionFixture::Drive::combined",
					"performance": "1", "value": map[string]any{
						"sequence": map[string]any{"elements": []map[string]any{{}}},
					},
				}},
				{"kind": "completed"},
			},
		},
		{
			name: "invalid-utf8", expected: contracts.ScenarioExecutionStatusUnestablished, invalidUTF8: true,
			frames: []map[string]any{{"kind": "notStarted", "reason": "corrupt-only-reason"}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			var runs atomic.Int32
			runner := scenarioWorkerControl(func(_ context.Context, launch, cancel []byte, read func(io.Reader) error) error {
				runs.Add(1)
				if test.beforeLaunch != nil {
					return test.beforeLaunch
				}
				var command struct {
					Binding json.RawMessage  `json:"binding"`
					Sources json.RawMessage  `json:"sources"`
					Inputs  []map[string]any `json:"inputs"`
				}
				if err := json.Unmarshal(launch, &command); err != nil {
					return err
				}
				var cancellation struct {
					Kind    string          `json:"kind"`
					Binding json.RawMessage `json:"binding"`
				}
				if err := json.Unmarshal(cancel, &cancellation); err != nil {
					return err
				}
				if cancellation.Kind != "cancel" || !bytes.Equal(command.Binding, cancellation.Binding) {
					return fmt.Errorf("native cancel does not match launch")
				}
				var entries []contracts.SourceFile
				if err := json.Unmarshal(command.Sources, &entries); err != nil {
					return err
				}
				if len(entries) != 1 || entries[0].Path != entry || entries[0].Contents != scenarioExecutionModel {
					return fmt.Errorf("launch did not preserve exact prepared source")
				}
				var binding struct{ ModelDigest string }
				if err := json.Unmarshal(command.Binding, &binding); err != nil {
					return err
				}
				if hash := fmt.Sprintf("%x", sha256.Sum256(command.Sources)); binding.ModelDigest != hash {
					return fmt.Errorf("source hash %s does not match binding %s", hash, binding.ModelDigest)
				}
				if len(command.Inputs) != 2 || command.Inputs[0]["feature"] != "right" ||
					command.Inputs[1]["feature"] != "left" {
					return fmt.Errorf("input order changed: %v", command.Inputs)
				}
				var stdout bytes.Buffer
				encoder := json.NewEncoder(&stdout)
				for index, fields := range test.frames {
					frame := map[string]any{"binding": command.Binding, "sequence": index + 1}
					for key, value := range fields {
						frame[key] = value
					}
					if err := encoder.Encode(frame); err != nil {
						return err
					}
				}
				stdout.WriteString(test.suffix)
				if test.invalidUTF8 {
					return read(bytes.NewReader(bytes.ReplaceAll(stdout.Bytes(), []byte("corrupt-only-reason"), []byte{0xff})))
				}
				return errors.Join(read(&stdout), test.afterRead)
			})
			root := writeScenarioModel(t, scenarioExecutionModel)
			harness := startScenarioAdapterWithWorker(t, root, scope, runner)
			resolution := contracts.EvidenceExchange{InvocationId: test.name, RequestId: "resolve"}
			selection := resolveExerciseModel(t, harness, resolution, caller, entry)
			if selection.Bound == nil {
				t.Fatalf("model resolution: %+v", selection)
			}
			call := scenarioPreparationCall(scope, resolution, entry, entry, "Drive", []string{"right=7", "left=3"})
			prepared := prepareExercise(t, harness, call)
			if prepared.ScenarioPreparation == nil || prepared.ScenarioPreparation.PreparedBindingId == nil {
				t.Fatalf("scenario preparation: %+v", prepared)
			}
			if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(entry)), []byte("package Changed {}"), 0o600); err != nil {
				t.Fatal(err)
			}
			exchange := contracts.EvidenceExchange{InvocationId: test.name, RequestId: "execute"}
			call.Exchange = &exchange
			call.Operation = contracts.ModelEvidenceOperationExercise
			call.PreparedBindingId = prepared.ScenarioPreparation.PreparedBindingId
			result := prepareExercise(t, harness, call)
			if result.ScenarioExecutionStatus != test.expected || result.Exchange == nil || *result.Exchange != exchange {
				t.Fatalf("unexpected execution: %+v blocker=%v", result, result.Blocker)
			}
			if test.expected == contracts.ScenarioExecutionStatusInterrupted {
				if result.Observations == nil || (len(result.Observations.ActionOrder) == 1) != test.wantActions {
					t.Fatalf("unexpected interrupted prefix: %+v", result.Observations)
				}
			} else if result.Observations != nil {
				t.Fatalf("unstarted or unknown result contains observations: %+v", result.Observations)
			}
			if retry := prepareExercise(t, harness, call); !reflect.DeepEqual(retry, result) || runs.Load() != 1 {
				t.Fatalf("replay changed receipt or launched again: %+v, %d runs", retry, runs.Load())
			}
		})
	}
}

func TestScenarioResolutionConfirmsMissingEntryInSelectedScope(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "scenario-project", SnapshotId: "verified-snapshot"}
	root := writeScenarioModel(t, scenarioExecutionModel)
	harness := startScenarioAdapter(t, root, scope)
	exchange := contracts.EvidenceExchange{InvocationId: "missing-entry", RequestId: "resolve"}
	caller := identity.AuthenticatedCaller{
		PrincipalId: "engineer-8", ProjectId: scope.ProjectId, Role: identity.CallerRoleEngineer,
	}
	result := resolveExerciseModel(t, harness, exchange, caller, "model/missing.sysml")
	if result.Exchange != exchange || result.Blocker != nil || result.Bound != nil ||
		result.ReadFailure == nil || result.ReadFailure.Scope != scope || result.ReadFailure.Reason == "" {
		t.Fatalf("resolution did not establish a scoped read failure: %+v", result)
	}
}
