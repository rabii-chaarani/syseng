package modelruntime

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type Provider func(context.Context, modelvalue.Slots) (modelvalue.Slots, error)

type Providers map[string]Provider

// Step identifies a performed action, transition, state entry, or provider call.
type Step struct {
	Kind string
	Name string
}

type Result struct {
	Slots modelvalue.Slots
	Trace []Step
}

type execution struct {
	program     *Program
	ctx         context.Context
	providers   Providers
	trace       []Step
	capture     *capture
	lookupError error
	records     map[uintptr]uint64
}

type completedAction struct {
	graph *action
	local *frame
}

// Run performs a named action with fresh input and local slots.
func (p *Program) Run(ctx context.Context, name string, slots modelvalue.Slots, providers Providers) (Result, error) {
	if err := p.checkProviders(name, nil, providers); err != nil {
		return Result{}, err
	}
	run := execution{program: p, ctx: ctx, providers: maps.Clone(providers)}
	completed, err := run.invoke(name, name, copySlots(slots))
	if err != nil {
		return Result{Trace: run.trace}, err
	}
	outputs, err := selectSlots(completed.local, completed.graph.Parameters, returnsOutput)
	return Result{Slots: outputs, Trace: run.trace}, err
}

func (r *execution) invoke(name, site string, inputs modelvalue.Slots) (*completedAction, error) {
	if err := r.ctx.Err(); err != nil {
		return nil, err
	}
	resolved, graph, err := r.program.action(name)
	if err != nil {
		return nil, err
	}
	local := r.frame(nil, nil)
	r.declare(local, graph.Parameters)
	r.declare(local, graph.Attributes)
	for _, key := range slices.Sorted(maps.Keys(inputs)) {
		if !slices.ContainsFunc(graph.Parameters, func(feature pin) bool {
			return feature.Name == key && acceptsInput(feature.Direction)
		}) {
			return nil, fmt.Errorf("%s: unknown input %q", site, key)
		}
		local.slots[key] = inputs[key]
	}
	bind(local, graph.Parameters, inputs, nil)
	bind(local, graph.Attributes, inputs, nil)
	for _, feature := range graph.Parameters {
		if acceptsInput(feature.Direction) {
			value, err := local.read(feature.Name)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", site, err)
			}
			if err := r.program.checkValue(feature, value); err != nil {
				return nil, fmt.Errorf("%s: %w", site, err)
			}
		}
	}
	if slices.Contains(r.program.table.Providers, resolved) {
		outputs, err := r.callProvider(site, local, graph.Parameters, nil)
		if err != nil {
			return nil, err
		}
		for name, value := range outputs {
			local.store(name, value)
		}
	} else if err := r.graph(graph, local, resolved); err != nil {
		return nil, err
	}
	return &completedAction{graph: graph, local: local}, nil
}

func (completed *completedAction) modeledFields() (modelvalue.Slots, error) {
	fields, err := selectSlots(completed.local, completed.graph.Parameters, directedPin)
	if err != nil {
		return nil, err
	}
	// The caller's model can project pins of named child steps.
	for _, step := range completed.graph.Nodes {
		if value, ok := completed.local.slots[step.Name].(modelvalue.Record); ok &&
			(step.Kind == "action" || step.Kind == "action usage") {
			fields[step.Name] = value
		}
	}
	return fields, nil
}

func acceptsInput(direction string) bool {
	return direction == "in" || direction == "inout"
}

func returnsOutput(direction string) bool {
	return direction == "out" || direction == "inout"
}

func directedPin(direction string) bool {
	return acceptsInput(direction) || returnsOutput(direction)
}

func selectSlots(env *frame, pins []pin, selected func(string) bool) (modelvalue.Slots, error) {
	result := make(modelvalue.Slots)
	for _, feature := range pins {
		if selected(feature.Direction) {
			value, err := env.read(feature.Name)
			if err != nil {
				return nil, err
			}
			result[feature.Name] = value
		}
	}
	return result, nil
}

func (r *execution) declare(env *frame, pins []pin) {
	for _, feature := range pins {
		if _, exists := env.slots[feature.Name]; !exists {
			env.slots[feature.Name] = nil
		}
	}
}

func (r *execution) evaluate(ref *expression, env *frame) (modelvalue.Value, error) {
	previousError := r.lookupError
	r.lookupError = nil
	value, err := r.program.expressions[ref.ID](env)
	if r.lookupError != nil {
		err = r.lookupError
	}
	r.lookupError = previousError
	if err != nil {
		return nil, fmt.Errorf("expression %q: %w", ref.ID, err)
	}
	return value, nil
}

func (r *execution) guard(ref *expression, env *frame) (bool, error) {
	if ref == nil {
		return true, nil
	}
	value, err := r.evaluate(ref, env)
	if err != nil {
		return false, err
	}
	result, ok := value.(bool)
	if !ok {
		return false, fmt.Errorf("guard %q returned %T, want Boolean", ref.ID, value)
	}
	return result, nil
}

func (r *execution) graph(graph *action, env *frame, scope string) error {
	if graph.Scope != "" {
		scope = graph.Scope
	}
	for _, step := range graph.Nodes {
		if (step.Kind == "action usage" || step.Kind == "action") && step.Name != "" {
			env.slots[step.Name] = nil
		}
	}
	current := graph.Initial
	for {
		if err := r.ctx.Err(); err != nil {
			return err
		}
		step := graph.nodes[current]
		if step.Kind == "action" || step.Kind == "action usage" {
			site := stepScope(step, scope)
			if err := r.perform(step, env, site); err != nil {
				return fmt.Errorf("%s: %w", site, err)
			}
		}
		if step.Kind == "end" || slices.Contains(graph.Finals, current) {
			return nil
		}
		next, err := r.successor(graph.edges[current], env)
		if err != nil {
			return fmt.Errorf("%s node %q: %w", scope, step.Name, err)
		}
		current = next
	}
}

func (r *execution) successor(edges []edge, env *frame) (int, error) {
	var alternative *edge
	for i := range edges {
		link := &edges[i]
		if link.Else {
			if alternative == nil {
				alternative = link
			}
			continue
		}
		allowed, err := r.guard(link.Guard, env)
		if err != nil {
			return 0, err
		}
		if allowed {
			return link.Target, nil
		}
	}
	if alternative != nil {
		return alternative.Target, nil
	}
	return 0, fmt.Errorf("no eligible succession")
}

func (r *execution) perform(step *node, parent *frame, site string) error {
	r.trace = append(r.trace, Step{Kind: "action", Name: site})
	local := r.frame(parent, nil)
	r.declare(local, step.Features)
	bind(local, step.Features, nil, func(direction string) bool { return direction != "out" })
	var output modelvalue.Slots
	if len(step.Performs) != 0 {
		inputs, err := selectSlots(local, step.Features, acceptsInput)
		if err != nil {
			return err
		}
		completed, err := r.invoke(step.Performs[0], site, inputs)
		if err != nil {
			return err
		}
		output, err = completed.modeledFields()
		if err != nil {
			return err
		}
	} else {
		var supplied modelvalue.Slots
		if names, required := r.program.table.SiteProviders[site]; required {
			var err error
			supplied, err = r.callProvider(site, local, step.Features, names)
			if err != nil {
				return err
			}
			for name, result := range supplied {
				local.store(name, result)
			}
		}
		bind(local, step.Features, supplied, func(direction string) bool { return direction == "out" })
		if err := r.body(step.Body, local, site); err != nil {
			return err
		}
		if err := r.block(step.Block, local, site); err != nil {
			return err
		}
		var err error
		output, err = selectSlots(local, step.Features, directedPin)
		if err != nil {
			return err
		}
	}
	if step.Name != "" {
		parent.store(step.Name, modelvalue.Record{Type: site, Fields: output})
	}
	return nil
}

func (r *execution) block(body *block, parent *frame, scope string) error {
	if body == nil {
		return nil
	}
	local := r.frame(parent, nil)
	if body.Graph != nil {
		r.declare(local, body.Graph.Parameters)
		r.declare(local, body.Graph.Attributes)
		bind(local, body.Graph.Parameters, nil, nil)
		bind(local, body.Graph.Attributes, nil, nil)
		if err := r.graph(body.Graph, local, scope); err != nil {
			return err
		}
	}
	return r.body(body.Statements, local, scope)
}

func (r *execution) body(statements []statement, env *frame, scope string) error {
	for _, stmt := range statements {
		if err := r.ctx.Err(); err != nil {
			return err
		}
		switch stmt.Kind {
		case "assign":
			if err := r.assign(stmt, env); err != nil {
				return err
			}
		case "if":
			allowed, err := r.guard(stmt.Condition, env)
			if err != nil {
				return err
			}
			branch := stmt.Else
			if allowed {
				branch = stmt.Then
			}
			if err := r.block(branch, env, scope); err != nil {
				return err
			}
		case "block":
			if err := r.block(stmt.Body, env, scope); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *execution) assign(stmt statement, env *frame) error {
	value, err := r.evaluate(stmt.Value, env)
	if err != nil {
		return err
	}
	if stmt.Chain == nil {
		return env.assign(stmt.Name, value)
	}
	current, err := r.evaluate(stmt.Chain.Base, env)
	if err != nil {
		return err
	}
	for _, step := range stmt.Chain.Steps {
		fields := recordFields(current)
		if fields == nil {
			return fmt.Errorf("assignment path %q has no record", step)
		}
		current = fields[step]
	}
	fields := recordFields(current)
	if fields == nil {
		return fmt.Errorf("assignment target %q has no record", stmt.Name)
	}
	fields[stmt.Name] = value
	if r.records == nil {
		r.records = make(map[uintptr]uint64)
	}
	r.records[reflect.ValueOf(fields).Pointer()]++
	return nil
}

func recordFields(value modelvalue.Value) modelvalue.Slots {
	switch record := value.(type) {
	case modelvalue.Record:
		return record.Fields
	case *modelvalue.Record:
		if record != nil {
			return record.Fields
		}
	}
	return nil
}

func copySlots(input modelvalue.Slots) modelvalue.Slots {
	copier := valueCopier{records: make(map[uintptr]modelvalue.Slots)}
	return copier.slots(input)
}

type valueCopier struct {
	records map[uintptr]modelvalue.Slots
}

func (c valueCopier) slots(input modelvalue.Slots) modelvalue.Slots {
	if input == nil {
		return make(modelvalue.Slots)
	}
	id := reflect.ValueOf(input).Pointer()
	if existing := c.records[id]; existing != nil {
		return existing
	}
	result := make(modelvalue.Slots, len(input))
	c.records[id] = result
	for name, value := range input {
		result[name] = c.value(value)
	}
	return result
}

func (c valueCopier) value(value modelvalue.Value) modelvalue.Value {
	switch value := value.(type) {
	case modelvalue.Record:
		value.Fields = c.slots(value.Fields)
		return value
	case *modelvalue.Record:
		if value == nil {
			return nil
		}
		return c.value(*value)
	case modelvalue.Sequence:
		result := make(modelvalue.Sequence, len(value))
		for i, item := range value {
			result[i] = c.value(item)
		}
		return result
	}
	return value
}
