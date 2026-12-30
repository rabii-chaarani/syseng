package verificationcontrols

import (
 "github.com/rabii-chaarani/syseng/tests/model/internal/solver"

	"slices"
	"strings"
	"testing"
)

func TestUC13Lifecycle(t *testing.T) {
	for _, order := range []string{"original mixed relocated clarified unspecified", "relocated mixed original unspecified clarified"} {
		t.Run(order, func(t *testing.T) { exerciseEdits(t, strings.Fields(order)) })
	}
}

func exerciseEdits(t *testing.T, order []string) {
	const moved = "core::parse|src/new:40|change syntax"
	cases := map[string]editReply{
		"original":    {Targets: []string{"core::parse|src/core:12|change syntax"}},
		"relocated":   {Targets: []string{moved}},
		"mixed":       {Targets: []string{moved}, Gaps: []string{"renderer"}},
		"clarified":   {Targets: []string{moved, "text::render|src/text:3|render new syntax"}},
		"unspecified": {Gaps: []string{"intended edit unspecified"}},
	}
	defs := []string{"package Fixture {", "private import ScalarValues::*;", "private import SysengUC13Lifecycle::*;", "private import SysengUC13Evidence::*;", "private import ControlFunctions::*;"}
	flags := []string{"-trace", "-schedule", "declared"}
	states := slices.Clone(flags)
	var parts, pins, reads, expected []string
	for _, name := range order {
		defs = append(defs, solver.Read(t, "testdata/UC13_"+name+".sysml.txt"))
		parts = append(parts, "part "+name+" { exhibit state life : Life_"+name+"; }")
		flags = append(flags, "-instantiate", "Fixture::"+name)
		states = append(states, "-state", "Fixture::Life_"+name)
		for _, field := range []struct{ key, kind, expr string }{
			{"status", "Boolean", "complete"}, {"gaps", "String[*]", "gaps"},
			{"targets", "String[*]", `targets->collect { in e : EditEvidence; e.qualifiedName + "|" + e.location + "|" + e.relevance }`},
		} {
			pin := name + "_" + field.key
			pins = append(pins, "out attribute "+pin+" : "+field.kind+";")
			reads = append(reads, "assign "+pin+" := "+name+".life.reply."+field.expr+";")
		}
		terminal := "completeReply"
		if len(cases[name].Gaps) > 0 {
			terminal = "incompleteReply"
		}
		expected = append(expected, cases[name].path()...)
		expected = append(expected, "retainReply", "evaluating -> "+terminal)
	}
	source := slices.Concat(defs, parts, []string{"action inspectAll {"}, pins, []string{"first start; then accept after 1 [SI::s]; then action inspect {"}, reads, []string{"} then done; } }"})
	flags = append(flags, "-action", "Fixture::inspectAll", "-advance", "2")
	observed := solver.Pins(checked(t, strings.Join(source, "\n"), flags, nil, 1)[0])
	for _, name := range order {
		cases[name].assert(t, observed, name+"_", "status")
	}
	machines := checked(t, strings.Join(append(defs, "}"), "\n"), append(states, "-advance", "2"), nil, len(order))
	if got := editEvents(machines, true); !slices.Equal(got, expected) {
		t.Errorf("events %v want %v", got, expected)
	}
	var lines []string
	for _, m := range machines {
		lines = append(lines, m.Lines...)
	}
	trace := strings.Join(lines, "\n")
	if strings.Count(trace, "Current state: evaluating") != len(order) || strings.Contains(trace, "choice step") {
		t.Fatal("missing evaluation or ambiguous choice")
	}
}
