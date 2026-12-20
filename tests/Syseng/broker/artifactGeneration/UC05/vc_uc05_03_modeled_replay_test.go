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

func TestVCUC0503(t *testing.T) {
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
		{"unreadable", "Stage9UC05Fixtures__unreadable_pvalue", "{\"affectedParts\": [], \"blockers\": [\"unreadable model\"], \"captureComplete\": true, \"executionFault\": [], \"files\": 0, \"incomplete\": false, \"remainingImplementation\": [], \"replyLanguage\": [], \"returnedFiles\": [], \"unresolvedDependencies\": [], \"verdict\": \"pass\"}", "null"}, {"unsupportedLanguage", "Stage9UC05Fixtures__unsupportedLanguage_pvalue", "{\"affectedParts\": [], \"blockers\": [\"unusable target language\"], \"captureComplete\": true, \"executionFault\": [], \"files\": 0, \"incomplete\": false, \"remainingImplementation\": [], \"replyLanguage\": [], \"returnedFiles\": [], \"unresolvedDependencies\": [], \"verdict\": \"pass\"}", "null"}, {"bothInputBlockers", "Stage9UC05Fixtures__bothInputBlockers_pvalue", "{\"affectedParts\": [], \"blockers\": [\"unreadable model\", \"unusable target language\"], \"captureComplete\": true, \"executionFault\": [], \"files\": 0, \"incomplete\": false, \"remainingImplementation\": [], \"replyLanguage\": [], \"returnedFiles\": [], \"unresolvedDependencies\": [], \"verdict\": \"pass\"}", "null"}, {"correctedRust", "Stage9UC05Fixtures__correctedRust_pvalue", "{\"affectedParts\": [], \"blockers\": [], \"captureComplete\": true, \"executionFault\": null, \"files\": 1, \"incomplete\": false, \"remainingImplementation\": [], \"replyLanguage\": \"Rust\", \"returnedFiles\": [\"main.rs\"], \"unresolvedDependencies\": [], \"verdict\": \"pass\"}", "null"},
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
			result, err := program.Run(ctx, "SysengUC05VerificationExecutionCases::CheckUnusableCodeGenerationInputs", slots, providers)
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
				if slot == "files" {
					if _, present := result.Slots[slot]; !present {
						t.Fatal("files observation is missing")
					}
					var count int
					if err := json.Unmarshal(want, &count); err != nil {
						t.Fatal(err)
					}
					var files modelvalue.Sequence
					switch value := raw.(type) {
					case nil:
					case modelvalue.Sequence:
						files = value
					case modelvalue.Record:
						files = modelvalue.Sequence{value}
					default:
						t.Fatalf("files observation is %T, want SourceFile records", value)
					}
					if len(files) != count {
						t.Fatalf("files observation contains %d records, want %d", len(files), count)
					}
					for i, file := range files {
						record, ok := file.(modelvalue.Record)
						if !ok || record.Type != "SysengWorkflowContracts::SourceFile" {
							t.Fatalf("files observation at %d is %#v, want a SourceFile record", i, file)
						}
					}
					continue
				}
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
