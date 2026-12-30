//go:build uc08_native_qualification

package uc08provider

import (
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name + ".sysml.txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
func value(n string) object           { return object{"intValue": n} }
func integer(feature, n string) input { return input{feature, "ScalarValues::Integer", value(n)} }
func requireValue(t *testing.T, obs []object, kind, n string) {
	t.Helper()
	for _, v := range obs {
		if v["kind"] == kind && reflect.DeepEqual(v["value"], value(n)) {
			return
		}
	}
	t.Fatalf("missing %s %s: %v", kind, n, obs)
}

func TestNativeProvider(t *testing.T) {
	drive := fixture(t, "DRIVE")
	inputs := []input{integer("left", "3"), integer("right", "7")}
	const scenario = "ScenarioExecutionFixture::Drive"
	definition := launch(t, scenario, []source{{entry, drive}}, inputs...)
	obs := receipt(t, run(t, 1, definition, ""), "completed")
	var bodies []object
	var values []object
	for _, v := range obs {
		if v["kind"] == "actionEntry" {
			bodies = append(bodies, v)
		}
		if item, ok := v["value"]; ok {
			values = append(values, object{"kind": v["kind"], "element": v["element"], "value": item})
		}
	}
	if len(bodies) != 2 || bodies[0]["element"] != scenario+"::readFirst" || bodies[1]["element"] != scenario+"::combine" || bodies[0]["performance"] == nil || bodies[1]["performance"] == nil || bodies[0]["performance"] == bodies[1]["performance"] {
		t.Fatal(obs)
	}
	if !reflect.DeepEqual(values, []object{
		{"kind": "assignment", "element": scenario + "::tens", "value": value("30")},
		{"kind": "assignment", "element": scenario + "::combined", "value": value("37")},
		{"kind": "output", "element": scenario + "::combined", "value": value("37")},
	}) {
		t.Fatal(obs)
	}
	usage := strings.TrimSuffix(strings.TrimSpace(drive), "}") + "    action Selected : Drive;\n}\n"
	selected := launch(t, "ScenarioExecutionFixture::Selected", []source{{entry, usage}}, inputs...)
	requireValue(t, receipt(t, run(t, 2, selected, ""), "completed"), "output", "37")
	sibling := launch(t, scenario, []source{{entry, "package Entry { private import ScenarioExecutionFixture::*; }"}, {"model/sibling.sysml", drive}}, inputs...)
	requireValue(t, receipt(t, run(t, 3, sibling, ""), "completed"), "output", "37")

	repeats := launch(t, "Repetitions::Run", []source{{entry, fixture(t, "REPETITIONS")}}, input{"values", "ScalarValues::Integer", object{"sequence": object{"elements": []object{value("3"), value("3")}}}}, integer("values", "7"))
	var outputs []any
	for _, v := range receipt(t, run(t, 4, repeats, ""), "completed") {
		if v["kind"] == "output" {
			outputs = append(outputs, v["value"])
		}
	}
	if !reflect.DeepEqual(outputs, []any{value("33")}) {
		t.Fatal(outputs)
	}

	receipt(t, run(t, 5, launch(t, "ScenarioExecutionFixture::Missing", definition.Sources, inputs...), ""), "notStarted")
	receipt(t, run(t, 6, launch(t, scenario, definition.Sources, inputs[0]), ""), "notStarted")
	receipt(t, run(t, 7, definition, "pre"), "notStarted")
	corrupt := definition
	corrupt.Sources = []source{{entry, drive + " "}}
	for _, v := range []struct {
		r      record
		reason string
	}{{run(t, 8, corrupt, ""), "digest"}, {run(t, 9, definition, "foreign"), "invalid cancel"}} {
		if v.r.status == 0 || len(v.r.frames) != 0 || !strings.Contains(v.r.stderr, v.reason) {
			t.Fatal(v)
		}
	}
	busy := launch(t, "Stop::Run", []source{{entry, fixture(t, "STOP")}})
	obs = receipt(t, run(t, 10, busy, "cancel"), "interrupted")
	if len(obs) < 2 || !reflect.DeepEqual(obs[:2], []object{
		{"kind": "actionEntry", "element": "Stop::Run::record", "performance": "2"},
		{"kind": "assignment", "element": "Stop::Run::retained", "performance": "2", "value": value("19")},
	}) {
		t.Fatal(obs)
	}
	fault := strings.NewReplacer("out attribute combined : Integer;", "out attribute combined : ScalarValues::Real;", "assign combined := tens + right;", "assign combined := tens / right;").Replace(drive)
	broken := launch(t, scenario, []source{{entry, fault}}, inputs[0], integer("right", "0"))
	requireValue(t, receipt(t, run(t, 11, broken, ""), "interrupted"), "assignment", "30")
	killed := run(t, 12, busy, "kill")
	if killed.status == 0 || len(killed.frames) == 0 || killed.frames[0]["kind"] != "admitted" {
		t.Fatal(killed)
	}
	for _, v := range killed.frames[1:] {
		if v["kind"] != "observed" {
			t.Fatal(v)
		}
	}

	state := fixture(t, "STATE")
	obs = receipt(t, run(t, 13, launch(t, "ProbeState::Drive", []source{{entry, state}}), ""), "completed")
	var kinds []string
	moved := false
	for _, v := range obs {
		kinds = append(kinds, v["kind"].(string))
		if v["kind"] == "stateTransition" && strings.HasSuffix(v["sourceState"].(string), "::idle") && strings.HasSuffix(v["targetState"].(string), "::accepted") {
			moved = true
		}
	}
	for _, k := range []string{"stateEnter", "stateExit", "send", "accept", "assignment"} {
		if !slices.Contains(kinds, k) {
			t.Fatal(k, kinds)
		}
	}
	if !moved || slices.Index(kinds, "send") >= slices.Index(kinds, "accept") || slices.Index(kinds, "accept") >= slices.Index(kinds, "stateExit") {
		t.Fatal(obs)
	}
	invalid := strings.NewReplacer("hits : Integer", "hits : ScalarValues::Real", "hits + 1", "hits / hits").Replace(state)
	entered := false
	for _, v := range receipt(t, run(t, 14, launch(t, "ProbeState::Drive", []source{{entry, invalid}}), ""), "interrupted") {
		if v["kind"] == "stateEnter" && strings.HasSuffix(v["element"].(string), "::idle") {
			entered = true
		}
		if v["kind"] == "stateTransition" && strings.HasSuffix(v["sourceState"].(string), "::idle") {
			t.Fatal(v)
		}
	}
	if !entered {
		t.Fatal("idle was not entered")
	}
	if run(t, 15, definition, "broken").status == 0 {
		t.Fatal("accepted closed output pipe")
	}

	repeated := fixture(t, "REPEATED_ENTRY")
	obs = receipt(t, run(t, 16, launch(t, "RepeatedEntry::Run", []source{{entry, repeated}}), ""), "completed")
	var entries []object
	var block string
	for _, v := range obs {
		if v["kind"] != "actionEntry" {
			continue
		}
		element := v["element"].(string)
		if strings.HasSuffix(element, "::a") || strings.HasSuffix(element, "#a") {
			entries = append(entries, v)
		}
		if block == "" && strings.Contains(element, "#*") {
			block = element
		}
	}
	if len(entries) != 2 || entries[0]["element"] != entries[1]["element"] || entries[0]["performance"] == nil || entries[1]["performance"] == nil || entries[0]["performance"] == entries[1]["performance"] {
		t.Fatal(obs)
	}
	span, _, _ := strings.Cut(block, "#")
	parts := strings.Split(span, ":")
	if len(parts) != 3 || parts[0] != entry {
		t.Fatal(block)
	}
	offset, e1 := strconv.Atoi(parts[1])
	length, e2 := strconv.Atoi(parts[2])
	if e1 != nil || e2 != nil || offset < 0 || offset > len(repeated) || length < 0 || length > len(repeated)-offset || !strings.HasPrefix(repeated[offset:offset+length], "while i < 1") {
		t.Fatal(block)
	}
}
