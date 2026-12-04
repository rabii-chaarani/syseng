package modelvalue_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func constant(value modelvalue.Value) modelvalue.Expr {
	return func(modelvalue.Scope) (modelvalue.Value, error) { return value, nil }
}

func read(name string) modelvalue.Expr {
	return func(scope modelvalue.Scope) (modelvalue.Value, error) {
		return modelvalue.Read(scope, name)
	}
}

func TestOrderedProjectionAndLazyPredicate(t *testing.T) {
	rows := modelvalue.Sequence{
		modelvalue.Record{Type: "Fixture::Row", Fields: modelvalue.Slots{"value": int64(1)}},
		modelvalue.Record{Type: "Fixture::Row", Fields: modelvalue.Slots{"value": int64(3)}},
		modelvalue.Record{Type: "Fixture::Row", Fields: modelvalue.Slots{"value": int64(3)}},
	}
	projected, err := modelvalue.Project(nil, "value", constant(rows))
	if err != nil || !reflect.DeepEqual(projected, modelvalue.Sequence{int64(1), int64(3), int64(3)}) {
		t.Fatalf("projection = %#v, %v", projected, err)
	}
	predicate := func(scope modelvalue.Scope) (modelvalue.Value, error) {
		return modelvalue.Apply(scope, ">", read("candidate"), read("threshold"))
	}
	selected, err := modelvalue.Collect(modelvalue.Slots{"threshold": int64(1)}, "select", "candidate",
		constant(projected), predicate)
	if err != nil || !reflect.DeepEqual(selected, modelvalue.Sequence{int64(3), int64(3)}) {
		t.Fatalf("selection = %#v, %v", selected, err)
	}
	fail := func(modelvalue.Scope) (modelvalue.Value, error) { return nil, errors.New("unselected branch ran") }
	got, err := modelvalue.Apply(nil, "and", constant(false), fail)
	if err != nil || got != false {
		t.Fatalf("short circuit = %#v, %v", got, err)
	}
}

func TestSequencePositionsAndObjectIdentity(t *testing.T) {
	rows := modelvalue.Sequence{int64(0)}
	got, err := modelvalue.Apply(nil, "index", constant(rows), constant(int64(1)))
	if err != nil || got != int64(0) {
		t.Fatalf("first element = %#v, %v", got, err)
	}
	if _, err := modelvalue.Apply(nil, "index", constant(rows), constant(int64(0))); err == nil {
		t.Fatal("accepted position zero")
	}

	a := modelvalue.Record{Type: "Fixture::Row", Fields: modelvalue.Slots{"value": int64(0)}}
	b := modelvalue.Record{Type: "Fixture::Row", Fields: modelvalue.Slots{"value": int64(0)}}
	for _, test := range []struct {
		left, right modelvalue.Value
		equal       bool
	}{
		{a, &a, true},
		{a, b, false},
		{rows, int64(0), true},
		{nil, modelvalue.Sequence{}, true},
		{nil, "", false},
	} {
		got, err := modelvalue.Apply(nil, "==", constant(test.left), constant(test.right))
		if err != nil || got != test.equal {
			t.Fatalf("%#v == %#v = %#v, %v", test.left, test.right, got, err)
		}
	}
}

func TestWholeSequencePredicates(t *testing.T) {
	a := modelvalue.Record{Type: "Fixture::A", Fields: modelvalue.Slots{}}
	b := modelvalue.Record{Type: "Fixture::B", Fields: modelvalue.Slots{}}
	for _, tc := range []struct {
		value modelvalue.Value
		want  bool
	}{
		{nil, true},
		{modelvalue.Sequence{a, a}, true},
		{modelvalue.Sequence{a, b}, false},
	} {
		got, err := modelvalue.CheckType(nil, false, []string{"Fixture::A"}, constant(tc.value))
		if err != nil || got != tc.want {
			t.Fatalf("istype %#v = %#v, %v", tc.value, got, err)
		}
	}
	available := modelvalue.Sequence{int64(1), int64(2)}
	for _, tc := range []struct {
		requested modelvalue.Sequence
		want      bool
	}{
		{modelvalue.Sequence{}, true},
		{modelvalue.Sequence{int64(1), int64(1)}, true},
		{modelvalue.Sequence{int64(2), int64(3)}, false},
	} {
		got, err := modelvalue.Apply(nil, "includes", constant(available), constant(tc.requested))
		if err != nil || got != tc.want {
			t.Fatalf("includes %#v = %#v, %v", tc.requested, got, err)
		}
	}
}

func TestConstructedIdentitySurvivesSnapshotCopy(t *testing.T) {
	value, err := modelvalue.Construct(nil, "Fixture::Plan", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := value.(modelvalue.Record)
	snapshot.Fields = modelvalue.Slots{}
	same, err := modelvalue.Apply(nil, "==", constant(value), constant(snapshot))
	if err != nil || same != true {
		t.Fatalf("retained model identity = %v, %v", same, err)
	}
}
