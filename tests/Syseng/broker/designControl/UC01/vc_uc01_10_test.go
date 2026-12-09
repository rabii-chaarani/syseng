// Code generated from the OpenSysML verification procedure. DO NOT EDIT.
package verification_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestVCUC0110(t *testing.T) {
	program, err := verificationProgram()
	if err != nil {
		t.Fatal(err)
	}
	var receiver *struct {
		Field, Type, Member, MemberType, Machine string
		Sites                                    []string
	}
	if err := json.Unmarshal([]byte("null"), &receiver); err != nil {
		t.Fatal(err)
	}
	for _, sample := range []struct{ name, expression, expected, trace string }{
		{"successful", "Stage9UC01Fixtures__successfulExample_pvalue", "{\"decision\": \"complete\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"\", \"verdict\": \"pass\"}", "null"}, {"artifactMissing", "Stage9UC01Fixtures__artifactMissingExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"the five-part assembly lacks matching current stage approvals\", \"verdict\": \"pass\"}", "null"}, {"wrongSliceRevision", "Stage9UC01Fixtures__wrongSliceRevisionExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"the five-part assembly lacks matching current stage approvals\", \"verdict\": \"pass\"}", "null"}, {"staleWholeCheck", "Stage9UC01Fixtures__staleWholeCheckExample_pvalue", "{\"decision\": \"unavailable\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"current validation evidence is incomplete\", \"verdict\": \"pass\"}", "null"}, {"needsTraceMissing", "Stage9UC01Fixtures__needsTraceMissingExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"an approved need is not traced to a requirement\", \"verdict\": \"pass\"}", "null"}, {"needsTraceOmitted", "Stage9UC01Fixtures__needsTraceOmittedExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"an approved need is not traced to a requirement\", \"verdict\": \"pass\"}", "null"}, {"traceEvidenceMissing", "Stage9UC01Fixtures__traceEvidenceMissingExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"trace evidence is missing or not for the current validation attempt\", \"verdict\": \"pass\"}", "null"}, {"traceEvidenceStale", "Stage9UC01Fixtures__traceEvidenceStaleExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"trace evidence is missing or not for the current validation attempt\", \"verdict\": \"pass\"}", "null"}, {"caseTraceMissing", "Stage9UC01Fixtures__caseTraceMissingExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"a requirement lacks a verification case with an expected result\", \"verdict\": \"pass\"}", "null"}, {"missingSimulation", "Stage9UC01Fixtures__missingSimulationExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"the agreed scenario set or its observed runs are incomplete\", \"verdict\": \"pass\"}", "null"}, {"staleSimulation", "Stage9UC01Fixtures__staleSimulationExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"scenario evidence is for a different revision\", \"verdict\": \"pass\"}", "null"}, {"scenarioTimeout", "Stage9UC01Fixtures__scenarioTimeoutExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"scenario execution timed out\", \"verdict\": \"pass\"}", "null"}, {"finalReplyMissing", "Stage9UC01Fixtures__finalReplyMissingExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"awaiting an engineer response\", \"verdict\": \"pass\"}", "null"}, {"finalReplyStale", "Stage9UC01Fixtures__finalReplyStaleExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"the response is not for this engineer's current draft offer\", \"verdict\": \"pass\"}", "null"}, {"architectureUnconfirmed", "Stage9UC01Fixtures__architectureUnconfirmedExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"architecture and interfaces were not reviewed against requirements\", \"verdict\": \"pass\"}", "null"}, {"simulationUnconfirmed", "Stage9UC01Fixtures__simulationUnconfirmedExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"the engineer has not confirmed expected simulation behaviour\", \"verdict\": \"pass\"}", "null"}, {"simplicityUnconfirmed", "Stage9UC01Fixtures__simplicityUnconfirmedExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"the engineer has not confirmed the simplest adequate model\", \"verdict\": \"pass\"}", "null"},
	} {
		t.Run(sample.name, func(t *testing.T) {
			input, err := modelExpressions[sample.expression](modelvalue.Slots{})
			if err != nil {
				t.Fatal(err)
			}
			slots := modelvalue.Slots{"example": input}
			providers := modelruntime.Providers{}
			ctx := context.Background()
			if receiver != nil {
				instance, err := program.NewMachine(receiver.Machine, nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				snapshot, err := instance.Start(ctx)
				if err != nil {
					t.Fatal(err)
				}
				subject := func(current modelruntime.Snapshot) modelvalue.Record {
					return modelvalue.Record{Type: receiver.Type, Fields: modelvalue.Slots{
						receiver.Member: modelvalue.Record{Type: receiver.MemberType, Fields: current.Slots},
					}}
				}
				slots[receiver.Field] = subject(snapshot)
				for _, site := range receiver.Sites {
					providers[site] = func(ctx context.Context, supplied modelvalue.Slots) (modelvalue.Slots, error) {
						message := supplied["message"]
						if sequence, ok := message.(modelvalue.Sequence); ok {
							switch len(sequence) {
							case 0:
								message = nil
							case 1:
								message = sequence[0]
							default:
								return nil, fmt.Errorf("controlled receiver requires one message")
							}
						}
						current := instance.Snapshot()
						if message != nil {
							record, ok := message.(modelvalue.Record)
							if !ok {
								return nil, fmt.Errorf("controlled receiver expected a record, got %T", message)
							}
							var err error
							current, err = instance.Send(ctx, modelruntime.Event{Type: record.Type, Payload: record})
							if err != nil {
								return nil, err
							}
						}
						return modelvalue.Slots{"receiver": subject(current)}, nil
					}
				}
			}
			result, err := program.Run(ctx, "SysengUC01DesignVerificationExecutionCases::CheckCompletionConditions", slots, providers)
			if err != nil {
				t.Fatalf("%v, trace %v", err, result.Trace)
			}
			var trace *struct{ Events, Steps []string }
			if err := json.Unmarshal([]byte(sample.trace), &trace); err != nil {
				t.Fatal(err)
			}
			if trace != nil {
				var steps []string
				for _, event := range result.Trace {
					if event.Kind != "action" {
						continue
					}
					name := event.Name
					if separator := strings.LastIndex(name, "::"); separator >= 0 {
						name = name[separator+2:]
					}
					if slices.Contains(trace.Events, name) {
						steps = append(steps, name)
					}
				}
				if !slices.Equal(steps, trace.Steps) {
					t.Errorf("action trace %v, want %v", steps, trace.Steps)
				}
			}
			var expected map[string]json.RawMessage
			if err := json.Unmarshal([]byte(sample.expected), &expected); err != nil {
				t.Fatal(err)
			}
			for slot, want := range expected {
				raw := result.Slots[slot]
				if string(want) == `{"$record": true}` {
					if sequence, ok := raw.(modelvalue.Sequence); ok && len(sequence) == 1 {
						raw = sequence[0]
					}
					if _, ok := raw.(modelvalue.Record); !ok {
						t.Errorf("%s got %T, want modeled record", slot, raw)
					}
					continue
				}
				if raw == nil && string(want) == "[]" {
					raw = modelvalue.Sequence{}
				}
				if sequence, ok := raw.(modelvalue.Sequence); ok && len(sequence) == 1 && want[0] != '[' {
					raw = sequence[0]
				}
				if raw != nil && want[0] == '[' {
					if _, ok := raw.(modelvalue.Sequence); !ok {
						raw = modelvalue.Sequence{raw}
					}
				}
				got, err := json.Marshal(raw)
				if err != nil {
					t.Fatal(err)
				}
				var canonical bytes.Buffer
				if err := json.Compact(&canonical, want); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, canonical.Bytes()) {
					t.Errorf("%s got %s, want %s", slot, got, &canonical)
				}
			}
		})
	}
}
