// Package modelvalue provides the values shared by generated Go expressions and workflows.
package modelvalue

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
)

// Value holds a modeled scalar, sequence, record, or nil for an absent value.
type Value = any

type Sequence []Value

type Slots map[string]Value

type Record struct {
	Type     string
	Fields   Slots
	identity *byte
}

func newRecord(typ string, fields Slots) Record {
	return Record{Type: typ, Fields: fields, identity: new(byte)}
}

type Scope interface {
	Lookup(string) (Value, bool)
}

type Expr func(Scope) (Value, error)

// Constant preserves the identity of a modeled package value across references.
func Constant(expression Expr) Expr {
	evaluate := sync.OnceValues(func() (Value, error) { return expression(Slots{}) })
	return func(Scope) (Value, error) { return evaluate() }
}

func (slots Slots) Lookup(name string) (Value, bool) {
	value, ok := slots[name]
	return value, ok
}

// List and Nonempty carry the modeled collection cardinality on a Go wire type.
type List[T any] []T
type Nonempty[T any] []T

func (items List[T]) MarshalJSON() ([]byte, error) {
	if items == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]T(items))
}

func (items *List[T]) UnmarshalJSON(data []byte) error {
	var values []T
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	if values == nil {
		return errors.New("expected a modeled array")
	}
	*items = values
	return nil
}

func (items Nonempty[T]) MarshalJSON() ([]byte, error) {
	if len(items) == 0 {
		return nil, errors.New("expected at least one modeled element")
	}
	return json.Marshal([]T(items))
}

func (items *Nonempty[T]) UnmarshalJSON(data []byte) error {
	var values List[T]
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	if len(values) == 0 {
		return errors.New("expected at least one modeled element")
	}
	*items = Nonempty[T](values)
	return nil
}

type modeledRecord interface {
	ModelType() string
}

func fieldName(field reflect.StructField) string {
	name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
	return name
}

// FromGo converts a declared Go payload into an executable model value.
func FromGo(value any) (Value, error) {
	return encodeValue(reflect.ValueOf(value))
}

func encodeValue(value reflect.Value) (Value, error) {
	for value.IsValid() && (value.Kind() == reflect.Interface || value.Kind() == reflect.Pointer) {
		value = value.Elem()
	}
	if !value.IsValid() {
		return nil, nil
	}
	switch value.Kind() {
	case reflect.Bool:
		return value.Bool(), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value.Int(), nil
	case reflect.String:
		return value.String(), nil
	case reflect.Array, reflect.Slice:
		values := make(Sequence, value.Len())
		for i := range values {
			var err error
			values[i], err = encodeValue(value.Index(i))
			if err != nil {
				return nil, err
			}
		}
		return values, nil
	case reflect.Struct:
		if record, ok := value.Interface().(Record); ok {
			return record, nil
		}
		if declared, ok := value.Interface().(modeledRecord); ok {
			fields := make(Slots, value.NumField())
			for i := 0; i < value.NumField(); i++ {
				field := value.Type().Field(i)
				name := fieldName(field)
				if name == "" || name == "-" {
					continue
				}
				if optionalEnum(field) && value.Field(i).IsZero() {
					fields[name] = nil
					continue
				}
				element, err := encodeValue(value.Field(i))
				if err != nil {
					return nil, fmt.Errorf("%s: %w", name, err)
				}
				fields[name] = element
			}
			return newRecord(declared.ModelType(), fields), nil
		}
	}
	return nil, fmt.Errorf("cannot bind Go type %s as a model value", value.Type())
}

// ToGo reads an executable slot through its generated payload type. The factory
// resolves concrete model types when the destination is an abstract contract.
func ToGo[T any](value Value, factory func(string) any) (T, error) {
	var result T
	err := decodeValue(value, reflect.ValueOf(&result).Elem(), factory)
	return result, err
}

func decodeValue(value Value, target reflect.Value, factory func(string) any) error {
	destination := target.Type()
	for destination.Kind() == reflect.Pointer {
		destination = destination.Elem()
	}
	if sequence, ok := value.(Sequence); ok && destination.Kind() != reflect.Slice {
		switch len(sequence) {
		case 0:
			value = nil
		case 1:
			value = sequence[0]
		}
	}
	if value == nil {
		switch target.Kind() {
		case reflect.Interface, reflect.Pointer, reflect.Slice:
			return nil
		default:
			return fmt.Errorf("required model value for %s is absent", target.Type())
		}
	}
	if target.Kind() == reflect.Pointer {
		next := reflect.New(target.Type().Elem())
		if err := decodeValue(value, next.Elem(), factory); err != nil {
			return err
		}
		target.Set(next)
		return nil
	}
	source := reflect.ValueOf(value)
	if source.Type().AssignableTo(target.Type()) {
		target.Set(source)
		return nil
	}
	if target.Kind() == reflect.Slice {
		sequence, ok := value.(Sequence)
		if !ok {
			sequence = Sequence{value}
		}
		result := reflect.MakeSlice(target.Type(), len(sequence), len(sequence))
		for i, item := range sequence {
			if err := decodeValue(item, result.Index(i), factory); err != nil {
				return fmt.Errorf("element %d: %w", i, err)
			}
		}
		target.Set(result)
		return nil
	}
	switch data := value.(type) {
	case Record:
		return decodeRecord(data, target, factory)
	default:
		if source.Kind() == target.Kind() && source.Type().ConvertibleTo(target.Type()) {
			target.Set(source.Convert(target.Type()))
			return nil
		}
	}
	return fmt.Errorf("cannot read model value %T as %s", value, target.Type())
}

// Optional enums are generated as named strings whose zero value represents absence.
func optionalEnum(field reflect.StructField) bool {
	_, option, _ := strings.Cut(field.Tag.Get("json"), ",")
	return option == "omitempty" && field.Type.Kind() == reflect.String && field.Type.PkgPath() != ""
}

func decodeRecord(record Record, target reflect.Value, factory func(string) any) error {
	if target.Kind() == reflect.Interface && factory != nil {
		prototype := factory(record.Type)
		if prototype != nil {
			concrete := reflect.New(reflect.TypeOf(prototype)).Elem()
			if err := decodeRecord(record, concrete, factory); err != nil {
				return err
			}
			if concrete.Type().Implements(target.Type()) {
				target.Set(concrete)
				return nil
			}
		}
	}
	if target.Kind() != reflect.Struct {
		return fmt.Errorf("model type %s cannot populate %s", record.Type, target.Type())
	}
	return decodeRecordFields(record, target, factory)
}

func decodeRecordFields(record Record, target reflect.Value, factory func(string) any) error {
	for i := 0; i < target.NumField(); i++ {
		field := target.Type().Field(i)
		name := fieldName(field)
		if name == "" || name == "-" {
			continue
		}
		value := record.Fields[name]
		if optionalEnum(field) {
			if sequence, ok := value.(Sequence); value == nil || (ok && len(sequence) == 0) {
				continue
			}
		}
		if err := decodeValue(value, target.Field(i), factory); err != nil {
			return fmt.Errorf("%s.%s: %w", record.Type, name, err)
		}
	}
	return nil
}
