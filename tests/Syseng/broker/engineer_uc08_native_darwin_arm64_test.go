//go:build darwin && arm64 && uc08_native_qualification

package broker_test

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
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type scenarioRouteNativeChild struct {
	executable string
	stops      atomic.Int32
	late       atomic.Int32
}

func (child *scenarioRouteNativeChild) RunScenario(ctx context.Context, launch, cancel []byte, read func(io.Reader) error) error {
	var call struct {
		Binding struct{ Scenario string }
	}
	if err := json.Unmarshal(launch, &call); err != nil {
		return err
	}
	stopAt := ""
	switch call.Binding.Scenario {
	case "NativeRoute::StopOnCommand":
		stopAt = "assignment"
	case "NativeRoute::LateStop":
		stopAt = "output"
	}
	command := exec.CommandContext(ctx, child.executable)
	stdin, err := command.StdinPipe()
	if err != nil {
		return err
	}
	var diagnostics bytes.Buffer
	command.Stderr = &diagnostics
	output, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	if err := command.Start(); err != nil {
		return err
	}
	if _, err := stdin.Write(launch); err != nil {
		_ = command.Process.Kill()
		_ = command.Wait()
		return err
	}
	var evidence io.Reader = output
	if stopAt == "" {
		_ = stdin.Close()
	} else {
		evidence = io.TeeReader(output, &scenarioRouteStop{
			kind: stopAt,
			cancel: func() {
				_, err := stdin.Write(cancel)
				_ = stdin.Close()
				if err == nil && stopAt == "assignment" {
					child.stops.Add(1)
				}
				if err == nil && stopAt == "output" {
					child.late.Add(1)
				}
			},
		})
	}
	if err := read(evidence); err != nil {
		_ = command.Process.Kill()
		_ = command.Wait()
		return fmt.Errorf("read native scenario evidence: %w (%s)", err, diagnostics.String())
	}
	if err := command.Wait(); err != nil {
		return fmt.Errorf("native scenario child: %w (%s)", err, diagnostics.String())
	}
	return nil
}

type scenarioRouteStop struct {
	kind   string
	tail   bytes.Buffer
	cancel func()
}

func (stop *scenarioRouteStop) Write(chunk []byte) (int, error) {
	if stop.cancel == nil {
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
		if frame.Observation.Kind == stop.kind {
			stop.cancel()
			stop.cancel = nil
			return len(chunk), nil
		}
	}
}

func TestEngineerUC08ExercisesNativeBranchesThroughProtectedSocket(t *testing.T) {
	const model = `package NativeRoute {
        private import ScalarValues::Boolean;
        private import ScalarValues::String;
        private import ScalarValues::Integer;
        action def Drive {
            in attribute quick : Boolean;
            out attribute seen : Integer;
            first start;
            then decide route;
                if quick then rapid;
                else careful;
            action rapid { assign seen := 37; }
            action careful { assign seen := 73; }
            merge joined;
            succession rapid then joined;
            succession careful then joined;
            succession joined then done;
        }
        attribute def Next;
        action def WaitLater {
            attribute progress : Integer;
            first start;
            then action record { assign progress := 19; }
            then action waitForNext accept next : Next;
            then done;
        }
        action def StopOnCommand {
            attribute progress : Integer;
            first start;
            then action record { assign progress := 41; }
            then while progress < 100000000 { assign progress := progress + 1; }
            then done;
        }
        action def LateStop {
            out attribute result : Integer;
            out attribute tail : String = "UC08_BULK_OUTPUT";
            first start;
            then action settle { assign result := 13; }
            then done;
        }
    }`
	const entry = "model/system_model.sysml"
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "model"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(entry)), []byte(strings.Replace(model, "UC08_BULK_OUTPUT", strings.Repeat("x", 128*1024), 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	executable, expected := os.Getenv("SYSENG_UC08_TEST_PROVIDER"), os.Getenv("SYSENG_UC08_TEST_PROVIDER_SHA256")
	if !filepath.IsAbs(executable) || len(expected) != 64 {
		t.Fatal("set SYSENG_UC08_TEST_PROVIDER and its expected SHA-256")
	}
	artifact, err := os.ReadFile(executable)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(artifact)) != expected {
		t.Fatalf("the packed scenario provider did not match its test pin: %v", err)
	}
	modeledCLI, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatal(err)
	}
	caller := contracts.AuthenticatedCaller{
		PrincipalId: "engineer-8", ProjectId: "project-exercise", Role: contracts.CallerRoleEngineer,
	}
	worker := &scenarioRouteNativeChild{executable: executable}
	adapter := modeladapter.Adapter{
		SysML: modeledCLI, Scope: brokercontracts.EvidenceScope{ProjectId: caller.ProjectId, SnapshotId: "native-route-snapshot"},
		SnapshotRoot: root, ScenarioWorker: worker,
	}
	admission := gateway.NewEngineerUC08AdmissionWithProvider(true, adapter.Run)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	identities := make(chan identityResult, 1)
	path := startEngineerUnixServer(t, ctx, identities, broker.UnixHandlers{
		EngineerWorkflow: broker.NewEngineerUC08WorkflowHandler(admission.AdmitEngineerScenario),
	})

	for _, scenario := range []struct{ input, action, output string }{
		{"quick=true", "NativeRoute::Drive::rapid", "seen = 37"},
		{"quick=false", "NativeRoute::Drive::careful", "seen = 73"},
	} {
		t.Run(scenario.input, func(t *testing.T) {
			input, err := json.Marshal(contracts.ExerciseScenario{
				ModelKey: entry, ScenarioKey: "Drive", SuppliedInputs: []string{scenario.input},
			})
			if err != nil {
				t.Fatal(err)
			}
			identities <- identityResult{caller: caller}
			wire := exchangeIPC(t, ctx, path, ipcEngineerWorkflow, input)
			if wire.Error != "" {
				t.Fatal(wire.Error)
			}
			var reply contracts.ScenarioExerciseReply
			if err := json.Unmarshal(wire.Payload, &reply); err != nil {
				t.Fatal(err)
			}
			if reply.Outcome != contracts.ScenarioOutcomeCompleted || reply.Reason != nil || reply.Observations == nil {
				t.Fatalf("native scenario did not complete through authenticated ingress: %+v", reply)
			}
			containsOutput := func(entries []string) bool {
				return slices.ContainsFunc(entries, func(value string) bool { return strings.HasSuffix(value, scenario.output) })
			}
			if !slices.Equal(reply.Observations.ActionOrder, []string{scenario.action}) ||
				!containsOutput(reply.Observations.StateChanges) || !containsOutput(reply.Observations.Outputs) {
				t.Fatalf("authenticated route lost the native branch effects: %+v", reply.Observations)
			}
		})
	}

	for _, stop := range []struct {
		key     string
		outcome contracts.ScenarioOutcome
		feature string
	}{
		{"Drive", contracts.ScenarioOutcomeBlockedBeforeStart, ""},
		{"WaitLater", contracts.ScenarioOutcomeInterrupted, "progress = 19"},
		{"StopOnCommand", contracts.ScenarioOutcomeInterrupted, "progress = 41"},
		{"LateStop", contracts.ScenarioOutcomeCompleted, "result = 13"},
	} {
		t.Run(stop.key+"-without-later-input", func(t *testing.T) {
			input, err := json.Marshal(contracts.ExerciseScenario{ModelKey: entry, ScenarioKey: stop.key})
			if err != nil {
				t.Fatal(err)
			}
			identities <- identityResult{caller: caller}
			wire := exchangeIPC(t, ctx, path, ipcEngineerWorkflow, input)
			if wire.Error != "" {
				t.Fatal(wire.Error)
			}
			var reply contracts.ScenarioExerciseReply
			if err := json.Unmarshal(wire.Payload, &reply); err != nil {
				t.Fatal(err)
			}
			if reply.Outcome != stop.outcome || (reply.Reason == nil) != (stop.outcome == contracts.ScenarioOutcomeCompleted) {
				t.Fatalf("expected %s with reason: %+v", stop.outcome, reply)
			}
			if stop.key == "StopOnCommand" && worker.stops.Load() != 1 {
				t.Fatal("cooperative stop was not delivered to the active child")
			}
			if stop.key == "LateStop" && worker.late.Load() != 1 {
				t.Fatal("late cancellation was not delivered after native completion")
			}
			if stop.key == "LateStop" && (reply.Observations == nil ||
				len(reply.Observations.Outputs) != 2 ||
				!slices.ContainsFunc(reply.Observations.Outputs, func(output string) bool {
					return strings.HasSuffix(output, "result = 13")
				}) ||
				!slices.ContainsFunc(reply.Observations.Outputs, func(output string) bool {
					return strings.HasSuffix(output, "tail = \""+strings.Repeat("x", 128*1024)+"\"")
				})) {
				t.Fatal("late cancellation lost a completed native output")
			}
			if stop.outcome == contracts.ScenarioOutcomeBlockedBeforeStart {
				if reply.Observations != nil || !strings.Contains(*reply.Reason, "missing input quick") {
					t.Fatalf("expected reason-only startup blocker: %+v", reply)
				}
			} else if reply.Observations == nil || len(reply.Observations.ActionOrder) == 0 ||
				!slices.ContainsFunc(reply.Observations.StateChanges, func(change string) bool {
					return strings.HasSuffix(change, stop.feature)
				}) {
				t.Fatalf("later behavior loss erased native progress: %+v", reply)
			}
		})
	}
}
