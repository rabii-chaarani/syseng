package modelruntime

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type Event struct {
	Type    string
	Payload modelvalue.Value
}

type Snapshot struct {
	State    string
	Slots    modelvalue.Slots
	Trace    []Step
	Accepted bool
}

// Instance owns the slots and current vertex of one state machine invocation.
type Instance struct {
	mu        sync.Mutex
	program   *Program
	graph     *machine
	name      string
	providers Providers
	slots     modelvalue.Slots
	trace     []Step
	current   *vertex
	failed    error
	run       *execution
	env       *frame
}

// NewMachine prepares an invocation and validates its provider bindings.
func (p *Program) NewMachine(name string, slots modelvalue.Slots, providers Providers) (*Instance, error) {
	graph := p.table.Machines[name]
	if graph == nil {
		return nil, fmt.Errorf("unknown state machine %q", name)
	}
	if err := p.checkProviders(name, graph, providers); err != nil {
		return nil, err
	}
	for _, key := range slices.Sorted(maps.Keys(slots)) {
		index := slices.IndexFunc(graph.Attributes, func(feature pin) bool { return feature.Name == key })
		if index < 0 {
			return nil, fmt.Errorf("%s: unknown state slot %q", name, key)
		}
		if slots[key] != nil {
			if err := p.checkValue(graph.Attributes[index], slots[key]); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
		}
	}
	return &Instance{
		program: p, graph: graph, name: name, providers: maps.Clone(providers), slots: copySlots(slots),
	}, nil
}

// Start enters the configured initial state and runs its automatic transitions.
func (i *Instance) Start(ctx context.Context) (Snapshot, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if err := i.available(ctx); err != nil {
		return i.snapshot(false), err
	}
	if i.current != nil {
		return i.snapshot(false), fmt.Errorf("%s: already started", i.name)
	}
	run := &execution{program: i.program, ctx: ctx, providers: i.providers}
	env := run.frame(nil, copySlots(i.slots))
	run.declare(env, i.graph.Attributes)
	bind(env, i.graph.Attributes, i.slots, nil)
	root := i.graph.vertices[i.graph.Machine]
	if err := run.behaviors(root.Entry, env, i.name); err != nil {
		return i.fail(err)
	}
	target, err := run.initial(i.graph, env)
	if err != nil {
		return i.fail(err)
	}
	if err := run.enter(target, env, i.name); err != nil {
		return i.fail(err)
	}
	target, err = run.settle(i.graph, target, env, i.name)
	if err != nil {
		return i.fail(err)
	}
	if err := i.commit(target, env, run.trace); err != nil {
		return i.fail(err)
	}
	i.run, i.env = run, env
	return i.snapshot(false), nil
}

// Send offers one signal to the invocation and runs subsequent automatic transitions.
func (i *Instance) Send(ctx context.Context, signal Event) (Snapshot, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if err := i.available(ctx); err != nil {
		return i.snapshot(false), err
	}
	if i.current == nil {
		return i.snapshot(false), fmt.Errorf("%s: has not started", i.name)
	}
	if signal.Type == "" {
		return i.snapshot(false), fmt.Errorf("%s: signal type is required", i.name)
	}
	actual := signal.Type
	if signal.Payload != nil {
		typed := valueType(signal.Payload)
		if !i.program.isType(typed, signal.Type) {
			return i.snapshot(false), fmt.Errorf("%s: signal payload type %q cannot be used as %q", i.name, typed, signal.Type)
		}
		actual = typed
	}
	run, env := i.run, i.env
	run.ctx, run.trace = ctx, nil
	for _, link := range i.graph.Transitions {
		trigger := link.Trigger
		if link.Source != i.current.ID || trigger == nil || trigger.Kind != "accept" ||
			!i.program.isType(actual, trigger.SignalType) {
			continue
		}
		parameters := make(modelvalue.Slots)
		if trigger.Payload != "" {
			if signal.Payload == nil {
				return i.snapshot(false), fmt.Errorf("%s: signal %q requires a payload", i.name, signal.Type)
			}
			parameters = copySlots(modelvalue.Slots{trigger.Payload: signal.Payload})
		}
		event := run.frame(env, parameters)
		eligible, err := run.guard(link.Guard, event)
		if err != nil {
			return i.fail(err)
		}
		if !eligible {
			continue
		}
		target, err := run.transition(i.graph, link, i.current, env, event, i.name)
		if err != nil {
			return i.fail(err)
		}
		target, err = run.settle(i.graph, target, env, i.name)
		if err != nil {
			return i.fail(err)
		}
		if err := i.commit(target, env, run.trace); err != nil {
			return i.fail(err)
		}
		return i.snapshot(true), nil
	}
	return i.snapshot(false), nil
}

// Snapshot returns a copy of the last completed state and its trace.
func (i *Instance) Snapshot() Snapshot {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.snapshot(false)
}

func (i *Instance) snapshot(accepted bool) Snapshot {
	state := ""
	if i.current != nil {
		state = i.current.Name
	}
	return Snapshot{State: state, Slots: copySlots(i.slots), Trace: slices.Clone(i.trace), Accepted: accepted}
}

func (i *Instance) commit(current *vertex, env *frame, trace []Step) error {
	slots, err := env.materialize()
	if err != nil {
		return err
	}
	i.current = current
	i.slots = copySlots(slots)
	i.trace = append(i.trace, trace...)
	return nil
}

func (i *Instance) available(ctx context.Context) error {
	if i.failed != nil {
		return i.failed
	}
	return ctx.Err()
}

func (i *Instance) fail(err error) (Snapshot, error) {
	// A provider may have taken effect before an execution error was reported.
	i.failed = fmt.Errorf("%s: execution stopped: %w", i.name, err)
	return i.snapshot(false), i.failed
}

func (r *execution) initial(graph *machine, env *frame) (*vertex, error) {
	for _, entry := range graph.EntryTransitions {
		eligible, err := r.guard(entry.Guard, env)
		if err != nil {
			return nil, err
		}
		if eligible {
			return graph.vertices[entry.Target], r.behaviors(entry.Effect, env, graph.Scope)
		}
	}
	if len(graph.EntryTransitions) == 0 {
		return graph.vertices[graph.Initial], nil
	}
	return nil, fmt.Errorf("no eligible initial transition")
}

func (r *execution) enter(current *vertex, env *frame, scope string) error {
	name := current.Scope
	if name == "" {
		name = scope + "::" + current.Name
	}
	r.trace = append(r.trace, Step{Kind: "state", Name: name})
	if err := r.behaviors(current.Entry, env, name); err != nil {
		return err
	}
	return r.behaviors(current.Do, env, name)
}

func (r *execution) transition(graph *machine, link transition, source *vertex, env, event *frame, scope string) (*vertex, error) {
	if err := r.behaviors(source.Exit, env, scope); err != nil {
		return nil, err
	}
	name := scope + "::" + link.Name
	if link.Scope != "" {
		name = link.Scope + "::" + link.Name
	}
	if err := r.behaviors(link.Effect, event, name); err != nil {
		return nil, err
	}
	r.trace = append(r.trace, Step{Kind: "transition", Name: name})
	target := graph.vertices[link.Target]
	return target, r.enter(target, env, scope)
}

func (r *execution) settle(graph *machine, current *vertex, env *frame, scope string) (*vertex, error) {
	for {
		if err := r.ctx.Err(); err != nil {
			return nil, err
		}
		link, err := r.automatic(graph, current.ID, env)
		if err != nil || link == nil {
			return current, err
		}
		current, err = r.transition(graph, *link, current, env, env, scope)
		if err != nil {
			return nil, err
		}
	}
}

func (r *execution) automatic(graph *machine, source int, env *frame) (*transition, error) {
	for index := range graph.Transitions {
		link := &graph.Transitions[index]
		if link.Source != source || (link.Trigger != nil && link.Trigger.Kind != "change") {
			continue
		}
		if t := link.Trigger; t != nil {
			changed, err := r.guard(t.condition(), env)
			if err != nil {
				return nil, err
			}
			if !changed {
				continue
			}
		}
		eligible, err := r.guard(link.Guard, env)
		if err != nil || eligible {
			return link, err
		}
	}
	return nil, nil
}

func (r *execution) behaviors(activities []behavior, env *frame, scope string) error {
	for _, item := range activities {
		name := item.Scope
		if name == "" {
			name = scope
		}
		if err := r.body(item.Body, env, name); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}
