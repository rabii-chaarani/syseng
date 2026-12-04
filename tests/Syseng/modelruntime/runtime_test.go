package modelruntime_test

import (
	"context"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const tables = `{
  "actions": {
    "demo::Save": {
      "name":"demo::Save", "scope":"demo::Save", "initial":0, "finals":[5],
      "parameters":[{"name":"allow","direction":"in"},{"name":"reply","direction":"out"}],
      "nodes":[
        {"id":0,"kind":"start"},
        {"id":1,"kind":"decision"},
        {"id":2,"kind":"action usage","name":"commit","scope":"demo::Save::commit",
         "performs":["demo::Store"],"features":[{"name":"value","direction":"in","value":{"id":"candidate"}}]},
        {"id":3,"kind":"action usage","name":"stage","scope":"demo::Save::stage",
         "body":[{"kind":"assign","name":"reply","value":{"id":"receipt"}}]},
        {"id":4,"kind":"action usage","name":"deny","scope":"demo::Save::deny",
         "body":[{"kind":"assign","name":"reply","value":{"id":"denied"}}]},
        {"id":5,"kind":"end"}
      ],
      "edges":[{"source":0,"target":1},{"source":1,"target":4,"else":true},
               {"source":1,"target":2,"guard":{"id":"allow"}},{"source":2,"target":3},
               {"source":3,"target":5},{"source":4,"target":5}]
    },
    "demo::Store": {
      "name":"demo::Store","scope":"demo::Store",
      "parameters":[{"name":"value","direction":"in"},{"name":"receipt","direction":"out"}]
    }
  },
  "providers":["demo::Store"],
  "supertypes":{"demo::Retry":["demo::Request"]},
  "machines": {
    "demo::Life": {
      "name":"demo::Life","scope":"demo::Life","machine":0,"initial":1,
      "attributes":[{"name":"current"},{"name":"reply"}],
      "vertices":[{"id":0,"kind":"state","name":"root"},
                  {"id":1,"kind":"state","name":"waiting"},
                  {"id":2,"kind":"state","name":"saving","entry":[
                    {"scope":"demo::Life::saving::entry","body":[
                      {"kind":"block","body":{"graph":{
                        "scope":"demo::Life::saving::entry","initial":0,"finals":[3],
                        "nodes":[{"id":0,"kind":"start"},
                                 {"id":1,"kind":"action usage","name":"run",
                                  "scope":"demo::Life::saving::entry::run","performs":["demo::Save"],
                                  "features":[{"name":"allow","direction":"in","value":{"id":"current"}}]},
                                 {"id":2,"kind":"action usage","name":"retain",
                                  "scope":"demo::Life::saving::entry::retain",
                                  "body":[{"kind":"assign","name":"reply","value":{"id":"runReply"}}]},
                                 {"id":3,"kind":"end"}],
                        "edges":[{"source":0,"target":1},{"source":1,"target":2},{"source":2,"target":3}]
                      }}}
                    ]}
                  ]},
                  {"id":3,"kind":"state","name":"closed"}],
      "entryTransitions":[{"target":1}],
      "transitions":[
        {"name":"submit","scope":"demo::Life","source":1,"target":2,
         "trigger":{"kind":"accept","signalType":"demo::Request","payload":"incoming"},
         "effect":[{"body":[{"kind":"assign","name":"current","value":{"id":"incoming"}}]}]},
        {"name":"done","scope":"demo::Life","source":2,"target":3,"guard":{"id":"ready"}}
      ]
    }
  }
}`

func value(v modelvalue.Value) modelvalue.Expr {
	return func(modelvalue.Scope) (modelvalue.Value, error) { return v, nil }
}

func lookup(name string) modelvalue.Expr {
	return func(scope modelvalue.Scope) (modelvalue.Value, error) {
		result, _ := scope.Lookup(name)
		return result, nil
	}
}

func field(name, key string) modelvalue.Expr {
	return func(scope modelvalue.Scope) (modelvalue.Value, error) {
		record, _ := scope.Lookup(name)
		return record.(modelvalue.Record).Fields[key], nil
	}
}

func load(t *testing.T) *modelruntime.Program {
	t.Helper()
	program, err := modelruntime.Load(tables, map[string]modelvalue.Expr{
		"allow": lookup("allow"), "current": field("current", "allow"), "incoming": lookup("incoming"),
		"candidate": value("revision-14"), "receipt": field("commit", "receipt"),
		"denied": value("denied"), "ready": value(true), "runReply": field("run", "reply"),
	})
	if err != nil {
		t.Fatal(err)
	}
	return program
}

func TestRunChecksProviderAndFollowsDeclaredBranch(t *testing.T) {
	program := load(t)
	ctx := context.Background()
	if _, err := program.Run(ctx, "demo::Save", modelvalue.Slots{"allow": true}, nil); err == nil ||
		!strings.Contains(err.Error(), "demo::Save::commit") {
		t.Fatalf("error = %v, want missing call-site provider", err)
	}
	calls := 0
	providers := modelruntime.Providers{"demo::Save::commit": func(_ context.Context, in modelvalue.Slots) (modelvalue.Slots, error) {
		calls++
		if len(in) != 1 || in["value"] != "revision-14" {
			t.Fatalf("commit received %v", in)
		}
		return modelvalue.Slots{"receipt": "committed"}, nil
	}}
	positive, err := program.Run(ctx, "demo::Save", modelvalue.Slots{"allow": true}, providers)
	if err != nil || positive.Slots["reply"] != "committed" || calls != 1 {
		t.Fatalf("positive = %#v, calls = %d, error = %v", positive, calls, err)
	}
	if len(positive.Trace) < 2 || positive.Trace[len(positive.Trace)-2].Name != "demo::Save::commit" ||
		positive.Trace[len(positive.Trace)-1].Name != "demo::Save::stage" {
		t.Fatalf("trace did not place the receipt before staging: %#v", positive.Trace)
	}
	negative, err := program.Run(ctx, "demo::Save", modelvalue.Slots{"allow": false}, providers)
	if err != nil || negative.Slots["reply"] != "denied" || calls != 1 {
		t.Fatalf("negative = %#v, calls = %d, error = %v", negative, calls, err)
	}
}

func TestLifecycleConsumesTypedEventsAndRetainsIsolatedReplies(t *testing.T) {
	program := load(t)
	ctx := context.Background()
	if _, err := program.NewMachine("demo::Life", nil, nil); err == nil {
		t.Fatal("a reachable provider binding must be validated before starting")
	}
	calls := 0
	providers := modelruntime.Providers{"demo::Save::commit": func(_ context.Context, _ modelvalue.Slots) (modelvalue.Slots, error) {
		calls++
		return modelvalue.Slots{"receipt": "committed"}, nil
	}}
	instances := make([]*modelruntime.Instance, 2)
	for i := range instances {
		instance, err := program.NewMachine("demo::Life", nil, providers)
		if err != nil {
			t.Fatal(err)
		}
		instances[i] = instance
		started, err := instance.Start(ctx)
		if err != nil || started.State != "waiting" {
			t.Fatalf("start = %#v, error = %v", started, err)
		}
	}
	first, second := instances[0], instances[1]
	ignored, err := first.Send(ctx, modelruntime.Event{Type: "other::Request"})
	if err != nil || ignored.Accepted || ignored.State != "waiting" || calls != 0 {
		t.Fatalf("unmatched event = %#v, calls = %d, error = %v", ignored, calls, err)
	}
	done, err := first.Send(ctx, modelruntime.Event{Type: "demo::Retry", Payload: modelvalue.Record{
		Type: "demo::Retry", Fields: modelvalue.Slots{"allow": true},
	}})
	if err != nil || !done.Accepted || done.State != "closed" || done.Slots["reply"] != "committed" || calls != 1 {
		t.Fatalf("accepted event = %#v, calls = %d, error = %v", done, calls, err)
	}
	if waiting := second.Snapshot(); waiting.State != "waiting" || waiting.Slots["reply"] != nil {
		t.Fatalf("second invocation received the first one's reply: %#v", waiting)
	}
	closed, err := first.Send(ctx, modelruntime.Event{Type: "demo::Retry"})
	if err != nil || closed.Accepted || closed.State != "closed" || calls != 1 {
		t.Fatalf("closed event = %#v, calls = %d, error = %v", closed, calls, err)
	}
}

func TestInlineProviderSuppliesReceiptToQualifiedOutput(t *testing.T) {
	const inline = `{
	  "actions":{"demo::Inline":{
	    "scope":"demo::Inline","initial":0,"finals":[3],
	    "parameters":[{"name":"count","direction":"in"},{"name":"reply","direction":"out"}],
	    "nodes":[
	      {"id":0,"kind":"start"},
	      {"id":1,"kind":"action usage","name":"save","scope":"demo::Inline::save",
	       "features":[{"name":"count","direction":"in","value":{"id":"count"}},
	                   {"name":"committed","direction":"out","types":["ScalarValues::Boolean"],"value":{"id":"untrusted"}}]},
	      {"id":2,"kind":"action usage","name":"stage","body":[
	        {"kind":"assign","name":"reply","value":{"id":"committed"}}
	      ]},
	      {"id":3,"kind":"end"}],
	    "edges":[{"source":0,"target":1},{"source":1,"target":2},{"source":2,"target":3}]
	  }},
	  "siteProviders":{"demo::Inline::save":["committed"]}
	}`
	program, err := modelruntime.Load(inline, map[string]modelvalue.Expr{
		"count": lookup("count"), "committed": field("save", "committed"), "untrusted": value(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	providers := modelruntime.Providers{"demo::Inline::save": func(_ context.Context, slots modelvalue.Slots) (modelvalue.Slots, error) {
		if len(slots) != 1 || slots["count"] != int64(40) {
			t.Errorf("provider inputs = %#v, want modeled count from the enclosing pin", slots)
		}
		return modelvalue.Slots{"committed": false}, nil
	}}
	result, err := program.Run(context.Background(), "demo::Inline", modelvalue.Slots{"count": int64(40)}, providers)
	if err != nil || result.Slots["reply"] != false {
		t.Fatalf("result = %#v, error = %v, want provider rejection", result, err)
	}
}

func TestOutputBindingsFollowChangedSlotsAndRetainRecordAssignments(t *testing.T) {
	const bindings = `{
	  "actions":{"demo::Bindings":{
	    "scope":"demo::Bindings","initial":0,"finals":[2],
	    "attributes":[{"name":"current","value":{"id":"initial"}}],
	    "parameters":[{"name":"changing","direction":"out","value":{"id":"constructChanging"}},
	                  {"name":"fixed","direction":"out","value":{"id":"constructFixed"}},
	                  {"name":"projection","direction":"out","value":{"id":"project"}}],
	    "nodes":[{"id":0,"kind":"start"},
	             {"id":1,"kind":"action usage","name":"update","body":[
	               {"kind":"assign","name":"count","chain":{"base":{"id":"fixed"}},"value":{"id":"updated"}},
	               {"kind":"assign","name":"current","value":{"id":"updated"}}
	             ]},
	             {"id":2,"kind":"end"}],
	    "edges":[{"source":0,"target":1},{"source":1,"target":2}]
	  }}
	}`
	record := func(count modelvalue.Value) modelvalue.Record {
		return modelvalue.Record{Type: "demo::Response", Fields: modelvalue.Slots{"count": count}}
	}
	program, err := modelruntime.Load(bindings, map[string]modelvalue.Expr{
		"initial": value(int64(3)), "updated": value(int64(48)), "fixed": lookup("fixed"),
		"constructChanging": func(scope modelvalue.Scope) (modelvalue.Value, error) {
			count, _ := scope.Lookup("current")
			return record(count), nil
		},
		"constructFixed": func(modelvalue.Scope) (modelvalue.Value, error) {
			return record(int64(3)), nil
		},
		"project": field("fixed", "count"),
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := program.Run(context.Background(), "demo::Bindings", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Slots["changing"].(modelvalue.Record).Fields["count"] != int64(48) ||
		result.Slots["fixed"].(modelvalue.Record).Fields["count"] != int64(48) ||
		result.Slots["projection"] != int64(48) {
		t.Fatalf("result = %#v, want all count values to be 48", result.Slots)
	}
}

func TestPerformedActionsRetainNestedPinsWithinTheCallingAction(t *testing.T) {
	const nested = `{
	  "actions":{
	    "demo::Inspect":{
	      "scope":"demo::Inspect","initial":0,"finals":[3],
	      "parameters":[{"name":"observed","direction":"out"}],
	      "nodes":[{"id":0,"kind":"start"},
	               {"id":1,"kind":"action usage","name":"execute","performs":["demo::Execute"]},
	               {"id":2,"kind":"action usage","name":"inspect","body":[
	                   {"kind":"assign","name":"observed","value":{"id":"launchCheck"}}]},
	               {"id":3,"kind":"end"}],
	      "edges":[{"source":0,"target":1},{"source":1,"target":2},{"source":2,"target":3}]
	    },
	    "demo::Execute":{
	      "scope":"demo::Execute","initial":0,"finals":[2],
	      "parameters":[{"name":"reply","direction":"out","value":{"id":"complete"}}],
	      "nodes":[{"id":0,"kind":"start"},
	               {"id":1,"kind":"action usage","name":"launch","features":[
	                   {"name":"checkId","direction":"in","value":{"id":"check"}}]},
	               {"id":2,"kind":"end"}],
	      "edges":[{"source":0,"target":1},{"source":1,"target":2}]
	    }
	  }
	}`
	launch := func(scope modelvalue.Scope) (modelvalue.Value, error) {
		return modelvalue.Project(scope, "launch", lookup("execute"))
	}
	program, err := modelruntime.Load(nested, map[string]modelvalue.Expr{
		"complete": value("completed"),
		"check":    value("linked-check"),
		"launchCheck": func(scope modelvalue.Scope) (modelvalue.Value, error) {
			return modelvalue.Project(scope, "checkId", launch)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := program.Run(context.Background(), "demo::Inspect", nil, nil)
	if err != nil || result.Slots["observed"] != "linked-check" {
		t.Fatalf("observed %v, error %v, trace %+v", result.Slots, err, result.Trace)
	}
	public, err := program.Run(context.Background(), "demo::Execute", nil, nil)
	if err != nil || len(public.Slots) != 1 || public.Slots["reply"] != "completed" {
		t.Fatalf("public outputs %v, want only the declared reply, error %v", public.Slots, err)
	}
}
