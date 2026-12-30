package verificationcontrols

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
)

type uc11WorkflowCase struct {
	Name    string         `json:"name"`
	Paths   []string       `json:"paths"`
	Actions []string       `json:"actions"`
	Values  map[string]any `json:"values"`
}

type uc11WorkflowExpectations struct {
	Cases                    []uc11WorkflowCase `json:"cases"`
	UnsupportedUpdateControl struct {
		Pin            string   `json:"pin"`
		Value          []string `json:"value"`
		CompanionPin   string   `json:"companionPin"`
		CompanionValue []string `json:"companionValue"`
	} `json:"unsupportedUpdateControl"`
}

func TestUC11Workflow(t *testing.T) {
	var want uc11WorkflowExpectations
	if err := json.Unmarshal([]byte(solver.Read(t, "testdata/UC11_workflow_expectations.json")), &want); err != nil || len(want.Cases) != 8 {
		t.Fatalf("invalid workflow expectations: %v", err)
	}
	c := checked(t, solver.Read(t, "testdata/UC11_workflow.sysml"), []string{"-trace", "-action", "UC11Trace::exercise"}, nil, 1)[0]
	pins := solver.Pins(c)
	tokens := uc11Tokens(c.Lines)

	for i, scenario := range want.Cases {
		t.Run(scenario.Name, func(t *testing.T) {
			if scenario.Name != fmt.Sprintf("call%d", i) || len(scenario.Paths) == 0 {
				t.Fatalf("unexpected workflow case %q", scenario.Name)
			}
			if err := uc11ComparePins(pins, uc11IndexedValues(scenario.Values, i)); err != nil {
				t.Error(err)
			}
			start, end := slices.Index(tokens, scenario.Name), slices.Index(tokens, fmt.Sprintf("inspect%d", i))
			if start < 0 || end <= start {
				t.Fatalf("missing call or inspection trace %d", i)
			}
			var route []string
			for _, token := range tokens[start+1 : end] {
				if slices.Contains(scenario.Actions, token) {
					route = append(route, token)
				}
			}
			if !slices.Equal(route, scenario.Actions) {
				t.Errorf("actions %v want %v", route, scenario.Actions)
			}
		})
	}

	corrupted := maps.Clone(pins)
	value, err := json.Marshal(want.UnsupportedUpdateControl.Value)
	if err != nil {
		t.Fatal(err)
	}
	companion, err := json.Marshal(want.UnsupportedUpdateControl.CompanionValue)
	if err != nil {
		t.Fatal(err)
	}
	corrupted[want.UnsupportedUpdateControl.Pin] = string(value)
	corrupted[want.UnsupportedUpdateControl.CompanionPin] = string(companion)
	expected := uc11IndexedValues(want.Cases[3].Values, 3)
	if err := uc11ComparePins(corrupted, expected); err == nil || !strings.Contains(err.Error(), want.UnsupportedUpdateControl.Pin) {
		t.Fatalf("accepted unsupported update control: %v", err)
	}
}

func uc11Tokens(lines []string) []string {
	var tokens []string
	for _, line := range lines {
		for _, match := range solver.Token.FindAllStringSubmatch(line, -1) {
			tokens = append(tokens, match[1])
		}
	}
	return tokens
}

func uc11IndexedValues(values map[string]any, index int) map[string]any {
	indexed := make(map[string]any, len(values))
	for name, value := range values {
		indexed[name+strconv.Itoa(index)] = value
	}
	return indexed
}

func uc11ComparePins(pins map[string]string, expected map[string]any) error {
	names := make([]string, 0, len(expected))
	for name := range expected {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		a, b := uc11FieldOrder(names[i]), uc11FieldOrder(names[j])
		if a == b {
			return names[i] < names[j]
		}
		return a < b
	})
	for _, name := range names {
		raw, ok := pins[name]
		if !ok {
			return fmt.Errorf("missing pin %s", name)
		}
		var got any
		if err := json.Unmarshal([]byte(raw), &got); err != nil {
			return fmt.Errorf("decode pin %s: %w", name, err)
		}
		want := expected[name]
		if _, list := want.([]any); list {
			gotItems, ok := uc11Strings(got)
			if !ok {
				return fmt.Errorf("pin %s is not a string collection: %v", name, got)
			}
			wantItems, ok := uc11Strings(want)
			if !ok {
				return fmt.Errorf("expected %s is not a string collection: %v", name, want)
			}
			sort.Strings(gotItems)
			sort.Strings(wantItems)
			if !slices.Equal(gotItems, wantItems) {
				return fmt.Errorf("pin %s got %v want %v", name, gotItems, wantItems)
			}
		} else if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("pin %s got %v want %v", name, got, want)
		}
	}
	return nil
}

func uc11FieldOrder(name string) int {
	for i, field := range []string{"uIds", "u", "rIds", "r", "unresolved", "updateGaps", "runGaps", "emptyUpdates", "emptyRuns", "partialUpdates", "partialRuns"} {
		remainder, ok := strings.CutPrefix(name, field)
		if ok {
			if remainder == "" {
				return i
			}
			if _, err := strconv.Atoi(remainder); err == nil {
				return i
			}
		}
	}
	return 100
}

func uc11Strings(value any) ([]string, bool) {
	switch v := value.(type) {
	case nil:
		return nil, true
	case string:
		return []string{v}, true
	case []any:
		out := make([]string, len(v))
		for i, item := range v {
			value, ok := item.(string)
			if !ok {
				return nil, false
			}
			out[i] = value
		}
		return out, true
	default:
		return nil, false
	}
}
