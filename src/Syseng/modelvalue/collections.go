package modelvalue

import (
	"fmt"
	"reflect"
	"slices"
)

func elements(value Value) Sequence {
	switch value := value.(type) {
	case nil:
		return nil
	case Sequence:
		return value
	default:
		return Sequence{value}
	}
}

func scalar(value Value) Value {
	if entries, ok := value.(Sequence); ok && len(entries) == 1 {
		return entries[0]
	}
	return value
}

func recordOf(value Value) (Record, bool) {
	switch value := value.(type) {
	case Record:
		return value, true
	case *Record:
		if value != nil {
			return *value, true
		}
	}
	return Record{}, false
}

func equal(left, right Value) bool {
	return slices.EqualFunc(elements(left), elements(right), func(a, b Value) bool {
		ra, aRecord := recordOf(a)
		rb, bRecord := recordOf(b)
		if aRecord || bRecord {
			if !aRecord || !bRecord || ra.Type != rb.Type {
				return false
			}
			if ra.identity != nil && rb.identity != nil {
				return ra.identity == rb.identity
			}
			return ra.Fields != nil && rb.Fields != nil &&
				reflect.ValueOf(ra.Fields).Pointer() == reflect.ValueOf(rb.Fields).Pointer()
		}
		return reflect.DeepEqual(a, b)
	})
}

func field(value Value, name string) (Value, error) {
	entry, ok := recordOf(value)
	if !ok {
		return nil, fmt.Errorf("cannot read field %q of %T", name, value)
	}
	return entry.Fields[name], nil
}

func Project(scope Scope, name string, base Expr) (Value, error) {
	value, err := base(scope)
	if err != nil || value == nil {
		return value, err
	}
	entries, sequence := value.(Sequence)
	if !sequence {
		return field(value, name)
	}
	projected := make(Sequence, 0, len(entries))
	for _, entry := range entries {
		got, err := field(entry, name)
		if err != nil {
			return nil, err
		}
		projected = append(projected, elements(got)...)
	}
	return projected, nil
}

func Collect(scope Scope, operation, parameter string, base, body Expr) (Value, error) {
	if operation != "select" && operation != "collect" && operation != "exists" && operation != "forAll" {
		return nil, fmt.Errorf("unsupported collection operation %q", operation)
	}
	value, err := base(scope)
	if err != nil {
		return nil, err
	}

	local := newFrame(scope)
	result := make(Sequence, 0)
	for _, candidate := range elements(value) {
		local.slots[parameter] = candidate
		got, err := body(local)
		if err != nil {
			return nil, err
		}
		if operation == "collect" {
			result = append(result, elements(got)...)
			continue
		}
		matched, err := boolean(got)
		if err != nil {
			return nil, err
		}
		switch operation {
		case "exists":
			if matched {
				return true, nil
			}
		case "forAll":
			if !matched {
				return false, nil
			}
		case "select":
			if matched {
				result = append(result, candidate)
			}
		}
	}
	switch operation {
	case "exists":
		return false, nil
	case "forAll":
		return true, nil
	default:
		return result, nil
	}
}

func matchesType(value Value, accepted []string) bool {
	if rec, ok := recordOf(value); ok {
		return slices.Contains(accepted, rec.Type)
	}
	switch value.(type) {
	case string:
		return slices.Contains(accepted, "ScalarValues::String")
	case int64:
		return slices.Contains(accepted, "ScalarValues::Integer")
	case bool:
		return slices.Contains(accepted, "ScalarValues::Boolean")
	default:
		return false
	}
}

func CheckType(scope Scope, cast bool, accepted []string, operand Expr) (Value, error) {
	value, err := operand(scope)
	if err != nil {
		return nil, err
	}
	if !cast {
		for _, entry := range elements(value) {
			if !matchesType(entry, accepted) {
				return false, nil
			}
		}
		return true, nil
	}
	if input, sequence := value.(Sequence); sequence {
		matches := make(Sequence, 0, len(input))
		for _, entry := range input {
			if matchesType(entry, accepted) {
				matches = append(matches, entry)
			}
		}
		return matches, nil
	}
	if matchesType(value, accepted) {
		return value, nil
	}
	return nil, nil
}
