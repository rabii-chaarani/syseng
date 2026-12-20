//go:build uc08_native_qualification

package modeladapter_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	identity "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestRunPreparedScenarioObservesSelectedInputsAndPreservesReplay(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "scenario-project", SnapshotId: "execution-snapshot"}
	native := nativeQualificationWorker(t, "")
	var launches atomic.Int32
	worker := scenarioWorkerControl(func(ctx context.Context, launch, cancel []byte, read func(io.Reader) error) error {
		launches.Add(1)
		return native.RunScenario(ctx, launch, cancel, read)
	})
	harness := startScenarioAdapterWithWorker(t, writeScenarioModel(t, scenarioExecutionModel), scope, worker)
	caller := identity.AuthenticatedCaller{
		PrincipalId: "engineer-8", ProjectId: scope.ProjectId, Role: identity.CallerRoleEngineer,
	}
	const entry = "model/system_model.sysml"
	for _, test := range []struct {
		name   string
		inputs []string
		output string
	}{
		{name: "forward", inputs: []string{"left=3", "right=7"}, output: "37"},
		{name: "reverse", inputs: []string{"right=3", "left=7"}, output: "73"},
	} {
		t.Run(test.name, func(t *testing.T) {
			before := launches.Load()
			resolution := contracts.EvidenceExchange{InvocationId: test.name, RequestId: "resolve-" + test.name}
			selection := resolveExerciseModel(t, harness, resolution, caller, entry)
			if selection.Exchange != resolution || selection.Bound == nil || selection.Bound.Scope != scope || selection.Bound.ModelEntry != entry {
				t.Fatalf("unexpected model resolution: %+v", selection)
			}

			call := scenarioPreparationCall(scope, resolution, entry, entry, "Drive", test.inputs)
			result := prepareExercise(t, harness, call)
			if result.Blocker != nil {
				t.Fatalf("prepare scenario: %s", *result.Blocker)
			}
			if result.ScenarioPreparation == nil || result.ScenarioPreparation.PreparedBindingId == nil ||
				result.ScenarioPreparation.Outcome != contracts.ScenarioPreparationOutcomeReady {
				t.Fatalf("unexpected scenario preparation: %+v", result)
			}

			run := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "run-" + test.name}
			call.Exchange = &run
			call.Operation = contracts.ModelEvidenceOperationExercise
			call.PreparedBindingId = result.ScenarioPreparation.PreparedBindingId

			for _, denied := range []struct {
				name   string
				change func(*contracts.ModelEvidenceCall)
			}{
				{name: "foreign snapshot", change: func(c *contracts.ModelEvidenceCall) { c.Scope.SnapshotId = "foreign" }},
				{name: "foreign invocation", change: func(c *contracts.ModelEvidenceCall) {
					c.Exchange = &contracts.EvidenceExchange{InvocationId: "foreign", RequestId: run.RequestId}
				}},
				{name: "changed entry", change: func(c *contracts.ModelEvidenceCall) { c.ModelEntry = "model/other.sysml" }},
				{name: "reordered inputs", change: func(c *contracts.ModelEvidenceCall) {
					c.Scenario = &contracts.ScenarioRequest{
						ModelKey: entry, ScenarioKey: "Drive", SuppliedInputs: []string{test.inputs[1], test.inputs[0]},
					}
				}},
			} {
				foreign := call
				denied.change(&foreign)
				result := prepareExercise(t, harness, foreign)
				if result.Blocker == nil || result.Observations != nil ||
					(result.ScenarioExecutionStatus != "" && result.ScenarioExecutionStatus != contracts.ScenarioExecutionStatusUnestablished) {
					t.Fatalf("%s received scenario execution evidence: %+v", denied.name, result)
				}
			}

			if count := launches.Load(); count != before {
				t.Fatalf("denied requests launched a native child: %d additional launches", count-before)
			}
			result = prepareExercise(t, harness, call)
			if result.Scope != scope || result.Exchange == nil || *result.Exchange != run ||
				result.ScenarioExecutionStatus != contracts.ScenarioExecutionStatusCompleted ||
				result.Blocker != nil || result.Observations == nil {
				if result.Blocker != nil {
					t.Fatalf("authorized prepared run failed: %s", *result.Blocker)
				}
				t.Fatalf("authorized prepared run did not complete with correlated observations: %+v", result)
			}
			want := []string{"ScenarioExecutionFixture::Drive::readFirst", "ScenarioExecutionFixture::Drive::combine"}
			if !slices.Equal(result.Observations.ActionOrder, want) {
				t.Fatalf("native action order = %v, want %v", result.Observations.ActionOrder, want)
			}
			if !slices.ContainsFunc(result.Observations.Outputs, func(output string) bool {
				label, value, found := strings.Cut(output, "=")
				return found && strings.HasSuffix(strings.TrimSpace(label), "combined") && strings.TrimSpace(value) == test.output
			}) {
				t.Fatalf("native outputs = %v, missing combined value %s", result.Observations.Outputs, test.output)
			}

			if replay := prepareExercise(t, harness, call); !reflect.DeepEqual(replay, result) {
				t.Fatalf("exact retransmission altered the terminal receipt: %+v", replay)
			}
			otherExchange := run
			otherExchange.RequestId += "-different"
			call.Exchange = &otherExchange
			if other := prepareExercise(t, harness, call); other.Blocker == nil || other.Observations != nil ||
				(other.ScenarioExecutionStatus != "" && other.ScenarioExecutionStatus != contracts.ScenarioExecutionStatusUnestablished) {
				t.Fatalf("a second request reused a consumed preparation: %+v", other)
			}
			if count := launches.Load(); count != before+1 {
				t.Fatalf("accepted binding launched %d times", count-before)
			}
		})
	}
}

// nativeQualificationWorker exercises the pinned binary's stdio. Device policy
// enforcement and cleanup use the product qualification route.
func nativeQualificationWorker(t *testing.T, stopMode string) scenarioWorkerControl {
	t.Helper()
	executable, expected := os.Getenv("SYSENG_UC08_TEST_PROVIDER"), os.Getenv("SYSENG_UC08_TEST_PROVIDER_SHA256")
	if !filepath.IsAbs(executable) || len(expected) != 64 {
		t.Fatal("set SYSENG_UC08_TEST_PROVIDER to an absolute path and supply its expected SHA-256")
	}
	artifact, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	if actual := fmt.Sprintf("%x", sha256.Sum256(artifact)); actual != expected {
		t.Fatalf("native provider digest %s does not match expected %s", actual, expected)
	}

	return func(ctx context.Context, launch, cancel []byte, read func(io.Reader) error) error {
		command := exec.CommandContext(ctx, executable)
		stdin, err := command.StdinPipe()
		if err != nil {
			return err
		}
		stdout, err := command.StdoutPipe()
		if err != nil {
			return err
		}
		var diagnostics bytes.Buffer
		command.Stderr = &diagnostics
		if err := command.Start(); err != nil {
			return err
		}
		if _, err := stdin.Write(launch); err != nil {
			_ = command.Process.Kill()
			_ = command.Wait()
			return err
		}
		var evidence io.Reader = stdout
		if stopMode != "" {
			stop := &nativeAssignmentStop{send: func() error {
				if stopMode == "disconnect" {
					return command.Process.Kill()
				}
				_, err := stdin.Write(cancel)
				if err != nil {
					return err
				}
				return stdin.Close()
			}}
			evidence = io.TeeReader(evidence, stop)
		} else {
			_ = stdin.Close()
		}
		if err := read(evidence); err != nil {
			_ = command.Process.Kill()
			_ = command.Wait()
			return fmt.Errorf("native evidence: %w (%s)", err, diagnostics.String())
		}
		if err := command.Wait(); err != nil {
			return fmt.Errorf("native provider: %w (%s)", err, diagnostics.String())
		}
		return nil
	}
}

// The harness observes a native assignment in the actual stream before sending
// the stop command. The adapter still verifies and projects the same stream.
type nativeAssignmentStop struct {
	tail bytes.Buffer
	send func() error
}

func (stop *nativeAssignmentStop) Write(chunk []byte) (int, error) {
	if stop.send == nil {
		return len(chunk), nil
	}
	stop.tail.Write(chunk)
	for {
		line, _, found := bytes.Cut(stop.tail.Bytes(), []byte{'\n'})
		if !found {
			return len(chunk), nil
		}
		var frame struct {
			Observation struct{ Kind string }
		}
		err := json.Unmarshal(line, &frame)
		stop.tail.Next(len(line) + 1)
		if err != nil {
			return 0, err
		}
		if frame.Observation.Kind == "assignment" {
			if err := stop.send(); err != nil {
				return 0, err
			}
			stop.send = nil
			return len(chunk), nil
		}
	}
}

func TestRunPreparedScenarioRetainsNativePrefixAfterCancel(t *testing.T) {
	result := runNativeStopControl(t, "cancel")
	if result.ScenarioExecutionStatus != contracts.ScenarioExecutionStatusInterrupted ||
		result.Blocker == nil || result.Observations == nil {
		if result.Blocker != nil {
			t.Log(*result.Blocker)
		}
		t.Fatalf("expected correlated native interruption: %+v", result)
	}
	if !slices.Contains(result.Observations.ActionOrder, "ScenarioCancellationFixture::Drive::beginWork") ||
		!slices.ContainsFunc(result.Observations.StateChanges, func(change string) bool {
			return strings.HasSuffix(change, "progress = 37")
		}) {
		t.Fatalf("confirmed native progress was absent after cancellation: %+v", result.Observations)
	}
}

func TestRunPreparedScenarioDoesNotReplayAfterNativeDisconnect(t *testing.T) {
	result := runNativeStopControl(t, "disconnect")
	if result.ScenarioExecutionStatus != contracts.ScenarioExecutionStatusUnestablished ||
		result.Blocker == nil || result.Observations != nil {
		t.Fatalf("disconnected native run established an outcome: %+v", result)
	}
}

func runNativeStopControl(t *testing.T, mode string) contracts.ModelEvidenceResult {
	t.Helper()
	const source = `package ScenarioCancellationFixture {
        private import ScalarValues::Integer;
        action def Drive {
            out attribute progress : Integer;
            first start;
            then action beginWork { assign progress := 37; }
            then while progress < 100000000 { assign progress := progress + 1; }
            then done;
        }
    }`
	root := writeScenarioModel(t, source)
	return runNativeScenario(t, root, "Drive", nil, mode)
}

func TestRunPreparedScenarioResolvesSiblingSource(t *testing.T) {
	root := writeScenarioModel(t, "package Entry { private import ScenarioExecutionFixture::*; }")
	if err := os.WriteFile(filepath.Join(root, "model", "scenario.sysml"), []byte(scenarioExecutionModel), 0o600); err != nil {
		t.Fatal(err)
	}
	result := runNativeScenario(t, root, "ScenarioExecutionFixture::Drive", []string{"left=3", "right=7"}, "")
	if result.ScenarioExecutionStatus != contracts.ScenarioExecutionStatusCompleted || result.Observations == nil {
		if result.Blocker != nil {
			t.Log(*result.Blocker)
		}
		t.Fatalf("native runner did not execute the prepared sibling: %+v", result)
	}
	if !slices.ContainsFunc(result.Observations.Outputs, func(output string) bool {
		return strings.HasSuffix(output, "combined = 37")
	}) {
		t.Fatalf("native sibling output missing: %+v", result.Observations)
	}
}

func runNativeScenario(t *testing.T, root, scenario string, inputs []string, stopMode string) contracts.ModelEvidenceResult {
	t.Helper()
	const entry = "model/system_model.sysml"
	scope := contracts.EvidenceScope{ProjectId: "scenario-project", SnapshotId: t.Name()}
	var launches atomic.Int32
	native := nativeQualificationWorker(t, stopMode)
	worker := scenarioWorkerControl(func(ctx context.Context, launch, cancel []byte, read func(io.Reader) error) error {
		launches.Add(1)
		return native.RunScenario(ctx, launch, cancel, read)
	})
	harness := startScenarioAdapterWithWorker(t, root, scope, worker)
	resolution := contracts.EvidenceExchange{InvocationId: t.Name(), RequestId: "resolve"}
	caller := identity.AuthenticatedCaller{
		PrincipalId: "engineer-8", ProjectId: scope.ProjectId, Role: identity.CallerRoleEngineer,
	}
	selected := resolveExerciseModel(t, harness, resolution, caller, entry)
	if selected.Bound == nil {
		t.Fatalf("native model resolution: %+v", selected)
	}
	call := scenarioPreparationCall(scope, resolution, entry, entry, scenario, inputs)
	prepared := prepareExercise(t, harness, call)
	if prepared.ScenarioPreparation == nil || prepared.ScenarioPreparation.PreparedBindingId == nil {
		if prepared.Blocker != nil {
			t.Log(*prepared.Blocker)
		}
		t.Fatalf("native scenario preparation: %+v", prepared)
	}
	run := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "execute"}
	call.Exchange = &run
	call.Operation = contracts.ModelEvidenceOperationExercise
	call.PreparedBindingId = prepared.ScenarioPreparation.PreparedBindingId
	result := prepareExercise(t, harness, call)
	if result.Exchange == nil || *result.Exchange != run {
		t.Fatalf("uncorrelated native receipt: %+v", result)
	}
	if replay := prepareExercise(t, harness, call); !reflect.DeepEqual(replay, result) || launches.Load() != 1 {
		t.Fatalf("native replay changed receipt or launched again: %+v, %d launches", replay, launches.Load())
	}
	return result
}
