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

func TestVCUC0111(t *testing.T) {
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
		{"allowOnly", "Stage9UC01Fixtures__allowOnlyExample_pvalue", "{\"decision\": \"question\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"the next selected stage is awaiting its inputs\", \"verdict\": \"pass\"}", "null"}, {"noAllow", "Stage9UC01Fixtures__noAllowExample_pvalue", "{\"decision\": \"rejected\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"no applicable allow rule\", \"verdict\": \"pass\"}", "null"}, {"wrongException", "Stage9UC01Fixtures__wrongExceptionExample_pvalue", "{\"decision\": \"rejected\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"a matching prohibition has no applicable exception\", \"verdict\": \"pass\"}", "null"}, {"partial", "Stage9UC01Fixtures__partialExample_pvalue", "{\"decision\": \"rejected\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"a matching prohibition has no applicable exception\", \"verdict\": \"pass\"}", "null"}, {"allExceptions", "Stage9UC01Fixtures__allExceptionsExample_pvalue", "{\"decision\": \"question\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"the next selected stage is awaiting its inputs\", \"verdict\": \"pass\"}", "null"}, {"noAllowWithException", "Stage9UC01Fixtures__noAllowWithExceptionExample_pvalue", "{\"decision\": \"rejected\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"no applicable allow rule\", \"verdict\": \"pass\"}", "null"}, {"failedWrite", "Stage9UC01Fixtures__failedWriteExample_pvalue", "{\"decision\": \"failed\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"authorised write failed\", \"verdict\": \"pass\"}", "null"}, {"editPayloadMissing", "Stage9UC01Fixtures__editPayloadMissingExample_pvalue", "{\"decision\": \"rejected\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"the proposed edit has no change payload\", \"verdict\": \"pass\"}", "null"}, {"protectedWrite", "Stage9UC01Fixtures__protectedWriteExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"the write revision is reused or the edit touches an unapproved scope\", \"verdict\": \"pass\"}", "null"}, {"protectedClaim", "Stage9UC01Fixtures__protectedClaimExample_pvalue", "{\"decision\": \"blocked\", \"matched\": true, \"observed\": {\"$record\": true}, \"reason\": \"the candidate claims a slice of another current approved draft\", \"verdict\": \"pass\"}", "null"},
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
			result, err := program.Run(ctx, "SysengUC01DesignVerificationExecutionCases::CheckAgentEditAuthorisation", slots, providers)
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
