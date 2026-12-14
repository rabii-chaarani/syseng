package modelvalue

import "fmt"

type Binding struct {
	Name string
	Expr Expr
}

type frame struct {
	parent   Scope
	slots    Slots
	defaults map[string]Expr
	active   map[string]bool
}

func newFrame(parent Scope) *frame {
	return &frame{parent: parent, slots: Slots{}, defaults: map[string]Expr{}, active: map[string]bool{}}
}

func (f *frame) Lookup(name string) (Value, bool) {
	value, found, _ := f.lookup(name)
	return value, found
}

func (f *frame) lookup(name string) (Value, bool, error) {
	if value, found := f.slots[name]; found {
		return value, true, nil
	}
	if expr, found := f.defaults[name]; found {
		if f.active[name] {
			return nil, true, fmt.Errorf("cyclic binding %q", name)
		}
		f.active[name] = true
		value, err := expr(f)
		delete(f.active, name)
		if err != nil {
			return nil, true, fmt.Errorf("binding %q: %w", name, err)
		}
		f.slots[name] = value
		return value, true, nil
	}
	return lookup(f.parent, name)
}

func lookup(scope Scope, name string) (Value, bool, error) {
	if f, ok := scope.(*frame); ok {
		return f.lookup(name)
	}
	if scope == nil {
		return nil, false, nil
	}
	value, found := scope.Lookup(name)
	return value, found, nil
}

func Read(scope Scope, name string) (Value, error) {
	value, _, err := lookup(scope, name)
	return value, err
}

func (f *frame) initialize(bindings []Binding) error {
	for _, binding := range bindings {
		f.defaults[binding.Name] = binding.Expr
	}
	for _, binding := range bindings {
		if _, _, err := f.lookup(binding.Name); err != nil {
			return err
		}
	}
	return nil
}

func (f *frame) bind(scope Scope, supplied []Binding) error {
	for _, argument := range supplied {
		value, err := argument.Expr(scope)
		if err != nil {
			return fmt.Errorf("argument %q: %w", argument.Name, err)
		}
		f.slots[argument.Name] = value
	}
	return nil
}

func Construct(scope Scope, typ string, supplied, defaults []Binding) (Value, error) {
	f := newFrame(scope)
	if err := f.bind(scope, supplied); err != nil {
		return nil, err
	}
	if err := f.initialize(defaults); err != nil {
		return nil, err
	}
	return newRecord(typ, f.slots), nil
}

func Calculate(scope Scope, supplied, defaults []Binding, result Expr) (Value, error) {
	f := newFrame(nil)
	if err := f.bind(scope, supplied); err != nil {
		return nil, err
	}
	if err := f.initialize(defaults); err != nil {
		return nil, err
	}
	return result(f)
}
