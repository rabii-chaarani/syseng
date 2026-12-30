package planprojection

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"reflect"
	"regexp"
	"slices"
	"testing"
	"time"
)

const (
	broker   = "LocalBroker.implement"
	host     = "AgentHostProfile.implement"
	dispatch = "PortContracts.AgentDispatchPort"
	review   = "PortContracts.EngineerReviewPort"
	requests = "LocalBroker.port.requests.implement"
	reviews  = "LocalBroker.port.reviews.implement"
	client   = "AgentHostProfile.port.check.implement"
	observer = "AgentHostProfile.port.observe.implement"
)

type tasks map[string]map[string]any
type request struct {
	Plan struct {
		Tasks tasks `json:"tasks"`
	} `json:"plan"`
	Scaffold json.RawMessage `json:"scaffold"`
	Split    bool            `json:"componentSubtasks"`
}

func fixture(t *testing.T) request {
	t.Helper()
	var input request
	data, err := os.ReadFile("testdata/request.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &input); err != nil {
		t.Fatal(err)
	}
	return input
}

// Observe the public compatibility function, including its argument after the call.
const adapter = `import copy,json,sys
from generate_tdd_plan import with_red_green
r=json.load(sys.stdin)
responses=[]
for options in json.loads(sys.argv[1]):
    try:
        tasks=with_red_green(r["plan"],r["scaffold"],**options)
        responses.append(copy.deepcopy({"tasks":tasks,"plan":r["plan"]}))
    except ValueError as error:
        responses.append({"error":str(error)})
json.dump(responses,sys.stdout)`

type observation struct {
	Tasks tasks
	Plan  map[string]tasks
	Error string
}

func observe(t *testing.T, payload []byte, options string) []observation {
	t.Helper()
	cmd := exec.Command("python3", "-B", "-c", adapter, options)
	cmd.Dir = "../../../planning"
	cmd.Stdin = bytes.NewReader(payload)
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("compatibility adapter: %v %s", err, raw)
	}
	var out []observation
	if err := json.Unmarshal(raw, &out); err != nil || len(out) == 0 {
		t.Fatalf("invalid response %s", raw)
	}
	return out
}

func project(t *testing.T, input request, split bool) tasks {
	t.Helper()
	input.Split = split
	payload, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "run", "./planning/tdd-plan", "project")
	cmd.Dir = "../../.."
	cmd.Stdin = bytes.NewReader(payload)
	output, err := cmd.CombinedOutput()
	if _, collision := input.Plan.Tasks[requests]; collision {
		observed := observe(t, payload, `[{"component_subtasks":true}]`)
		pattern := regexp.MustCompile("already exists.*" + regexp.QuoteMeta(requests))
		if err == nil || !pattern.Match(output) || !pattern.MatchString(observed[0].Error) {
			t.Fatalf("collision not rejected by both commands: %s / %v", output, observed)
		}
		return nil
	}
	if err != nil {
		t.Fatalf("project: %v %s", err, output)
	}
	var result tasks
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func compareAdapter(t *testing.T, in request, options string, expected ...tasks) {
	t.Helper()
	payload, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	replies := observe(t, payload, options)
	if len(replies) != len(expected) {
		t.Fatal("missing compatibility response")
	}
	for i, want := range expected {
		if !reflect.DeepEqual(replies[i].Tasks, want) || !reflect.DeepEqual(replies[i].Plan, map[string]tasks{"tasks": in.Plan.Tasks}) {
			t.Fatalf("adapter output or input changed on call %d", i)
		}
	}
}

func TestSplitEndpoints(t *testing.T) {
	in := fixture(t)
	original := project(t, in, false)
	got := project(t, in, true)
	compareAdapter(t, in, `[{},{"component_subtasks":true},{}]`, original, got, original)
	if !reflect.DeepEqual(original, project(t, in, false)) {
		t.Error("default projection changed")
	}
	for _, key := range []string{broker + ".red", "LocalBroker.check"} {
		if got[key] == nil || !reflect.DeepEqual(got[key], original[key]) {
			t.Errorf("changed %s", key)
		}
	}
	check := func(key, field string, want ...any) {
		if !reflect.DeepEqual(got[key][field], want) {
			t.Errorf("%s %s got %v want %v", key, field, got[key][field], want)
		}
	}
	check(broker, "subtasks", requests, reviews)
	check(host, "subtasks", client, observer)
	check(broker, "prerequisites", broker+".red", requests, reviews)
	check(requests+".red", "prerequisites", "Setup.check", dispatch)
	if !slices.Contains(got[requests+".red"]["model"].([]any), any("Architecture::LocalBroker::requests")) {
		t.Error("request lost model reference")
	}
	check(requests, "prerequisites", requests+".red", broker+".red")
	if got[client+".red"]["phase"] != "red" {
		t.Error("wrong client phase")
	}
	check(client, "prerequisites", client+".red", host+".red")
	check("Syseng.wire.requests.red", "prerequisites", requests, client, dispatch)
	check("LocalBroker.wire.otherRequests.red", "prerequisites", requests, "Peer.UC06", dispatch)
	check("LocalBroker.wire.reviews.red", "prerequisites", reviews, "Peer.UC06", review)
	check("Syseng.wire.observations", "prerequisites", "Syseng.wire.observations.red")
}

func TestKeepSingleAndAmbiguous(t *testing.T) {
	in := fixture(t)
	delete(in.Plan.Tasks, "LocalBroker.wire.reviews")
	in.Plan.Tasks[broker]["prerequisites"] = []any{"Setup.check", dispatch}
	in.Plan.Tasks["Syseng.wire.observations"]["model"].([]any)[1] = "Unmapped::Host::observe"
	split, original := project(t, in, true), project(t, in, false)
	compareAdapter(t, in, `[{"component_subtasks":true},{}]`, split, original)
	if !reflect.DeepEqual(split, original) {
		t.Fatal("ambiguous or single port split")
	}
}

func TestConflictingContracts(t *testing.T) {
	in := fixture(t)
	deps := in.Plan.Tasks["LocalBroker.wire.otherRequests"]["prerequisites"].([]any)
	deps[len(deps)-1] = review
	got := project(t, in, true)
	compareAdapter(t, in, `[{"component_subtasks":true}]`, got)
	if _, ok := got[broker]["subtasks"]; ok {
		t.Error("split conflicting broker")
	}
	if _, ok := got[requests]; ok {
		t.Error("created conflicting endpoint task")
	}
	if !slices.Contains(got["LocalBroker.wire.reviews.red"]["prerequisites"].([]any), any(broker)) {
		t.Error("lost broad broker dependency")
	}
	if !reflect.DeepEqual(got[host]["subtasks"], []any{client, observer}) {
		t.Error("unrelated host lost endpoints")
	}
}

func TestExistingEndpoint(t *testing.T) {
	in := fixture(t)
	in.Plan.Tasks[requests] = map[string]any{"group": "LocalBroker", "label": "LocalBroker", "outcome": "Exercise the approved scope.", "model": []any{}, "prerequisites": []any{}}
	project(t, in, true)
}
