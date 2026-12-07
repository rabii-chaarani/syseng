package modelruntime

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type frame struct {
	run      *execution
	slots    modelvalue.Slots
	parent   *frame
	bindings map[string]*binding
	version  map[string]uint64
}

type slot struct {
	frame *frame
	name  string
}

type binding struct {
	*expression
	resolved, busy bool
	slots          map[slot]uint64
	order          []slot
	records        map[uintptr]uint64
}

type capture struct {
	target slot
	*binding
}

func (r *execution) frame(parent *frame, slots modelvalue.Slots) *frame {
	if slots == nil {
		slots = make(modelvalue.Slots)
	}
	return &frame{run: r, slots: slots, parent: parent, bindings: make(map[string]*binding), version: make(map[string]uint64)}
}

func (f *frame) Lookup(name string) (modelvalue.Value, bool) {
	for current := f; current != nil; current = current.parent {
		key := slot{current, name}
		capture := f.run.capture
		if capture != nil && capture.target == key {
			// A binding can bind a pin from a same-named enclosing feature.
			continue
		}
		if _, exists := current.slots[name]; !exists {
			continue
		}
		value, err := current.read(name)
		if err != nil {
			f.run.lookupError = err
			return nil, false
		}
		if capture != nil {
			if _, seen := capture.slots[key]; !seen {
				capture.order = append(capture.order, key)
			}
			capture.slots[key] = current.version[name]
			capture.readRecords(value, f.run.records)
		}
		return value, true
	}
	return nil, false
}

func (f *frame) read(name string) (modelvalue.Value, error) {
	initial := f.bindings[name]
	if initial == nil {
		return f.slots[name], nil
	}
	if initial.busy {
		return nil, fmt.Errorf("cyclic binding for %q", name)
	}
	initial.busy = true
	defer func() { initial.busy = false }()
	stale, err := f.stale(initial)
	if err != nil {
		return nil, err
	}
	if !stale {
		return f.slots[name], nil
	}
	old := f.run.capture
	initial.slots = make(map[slot]uint64)
	initial.order = initial.order[:0]
	initial.records = make(map[uintptr]uint64)
	f.run.capture = &capture{slot{f, name}, initial}
	value, err := f.run.evaluate(initial.expression, f)
	f.run.capture = old
	if err != nil {
		return nil, fmt.Errorf("bind %q: %w", name, err)
	}
	f.slots[name] = value
	f.version[name]++
	initial.resolved = true
	return value, nil
}

func (f *frame) stale(initial *binding) (bool, error) {
	if !initial.resolved {
		return true, nil
	}
	for _, key := range initial.order {
		if _, err := key.frame.read(key.name); err != nil {
			return false, err
		}
		if key.frame.version[key.name] != initial.slots[key] {
			return true, nil
		}
	}
	for key, version := range initial.records {
		if f.run.records[key] != version {
			return true, nil
		}
	}
	return false, nil
}

func (initial *binding) readRecords(value modelvalue.Value, versions map[uintptr]uint64) {
	if sequence, ok := value.(modelvalue.Sequence); ok {
		for _, entry := range sequence {
			initial.readRecords(entry, versions)
		}
		return
	}
	fields := recordFields(value)
	if fields == nil {
		return
	}
	identity := reflect.ValueOf(fields).Pointer()
	if _, seen := initial.records[identity]; !seen {
		initial.records[identity] = versions[identity]
		for _, field := range fields {
			initial.readRecords(field, versions)
		}
	}
}

func (f *frame) store(name string, value modelvalue.Value) {
	delete(f.bindings, name)
	f.slots[name] = value
	f.version[name]++
}

func (f *frame) assign(name string, value modelvalue.Value) error {
	for current := f; current != nil; current = current.parent {
		if _, found := current.slots[name]; found {
			current.store(name, value)
			return nil
		}
	}
	return fmt.Errorf("assignment to undeclared slot %q", name)
}

func (f *frame) materialize() (modelvalue.Slots, error) {
	for _, name := range slices.Sorted(maps.Keys(f.slots)) {
		if _, err := f.read(name); err != nil {
			return nil, err
		}
	}
	return f.slots, nil
}

func bind(env *frame, pins []pin, supplied modelvalue.Slots, selected func(string) bool) {
	for _, feature := range pins {
		if _, bound := supplied[feature.Name]; bound || feature.Value == nil ||
			(selected != nil && !selected(feature.Direction)) {
			continue
		}
		env.bindings[feature.Name] = &binding{expression: feature.Value}
	}
}
