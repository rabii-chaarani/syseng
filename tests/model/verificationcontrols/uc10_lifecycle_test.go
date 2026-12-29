package verificationcontrols

import (
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"

	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type linkedAttempts struct {
	States []string
	Paths  [][]string
}

func TestUC10Lifecycle(t *testing.T) {
	var want linkedAttempts
	if err := json.Unmarshal([]byte(solver.Read(t, linkedData+"lifecycle.json")), &want); err != nil || len(want.States) != 9 || len(want.Paths) != 9 {
		t.Fatalf("attempt expectations: %v", err)
	}
	for _, mode := range []string{"exhibited", "declared", "reverse"} {
		t.Run(mode, func(t *testing.T) {
			schedule, fixture, n := mode, "parallel", 10
			if mode == "exhibited" {
				schedule, fixture, n = "declared", "exhibited", 1
			}
			flags := []string{"-trace", "-schedule", schedule}
			for i := range want.States {
				flags = append(flags, "-instantiate", fmt.Sprintf("Fixture::attempt%d", i))
			}
			if mode != "exhibited" {
				for i := range want.States {
					flags = append(flags, "-state", fmt.Sprintf("Fixture::attempt%d::life Fixture::attempt%d", i, i))
				}
			}
			flags = append(flags, "-action", "Fixture::observe", "-advance", "3")
			reports := checked(t, solver.Read(t, linkedData+fixture+".sysml"), flags, nil, n)
			if mode == "exhibited" {
				pins := solver.Pins(reports[0])
				if pins["firstRead"] != "true" || pins["laterRead"] != "true" {
					t.Fatalf("exhibited replies %v", pins)
				}
				return
			}
			want.checkOverlap(t, reports[0].Lines, reports[1:])
		})
	}
}

func (want linkedAttempts) checkOverlap(t *testing.T, lines []string, states []check) {
	const begin = "[trace] enter action node: state behavior evaluate"
	const end = "[trace] leave action node: state behavior evaluate"
	n := len(want.States)
	first := slices.IndexFunc(lines, func(line string) bool { return strings.HasPrefix(line, "[trace] transition:") })
	if first < 0 || slicesCount(lines[:first], "[trace] enter: verifying") != n || slicesCount(lines, begin) != n || slicesCount(lines, end) != n {
		t.Fatal("not all attempts overlap and finish")
	}
	observed, expected := map[string]int{}, map[string]int{}
	for _, state := range want.States {
		expected["verifying -> "+state]++
	}
	for _, line := range lines {
		if m := transition.FindStringSubmatch(line); m != nil {
			observed[m[1]]++
		}
	}
	if !maps.Equal(observed, expected) {
		t.Fatalf("transitions %v want %v", observed, expected)
	}
	retained := map[int]string{}
	seen := map[string]bool{}
	for i, line := range lines {
		if line != begin {
			continue
		}
		last := slices.Index(lines[i:], end)
		if last < 0 {
			t.Fatal("missing evaluation end")
		}
		execution := strings.Join(lines[i:i+last], "\n")
		index := attemptIndex(t, execution, `eval chain behaviour -> "behaviour(\d+)"`, n)
		if _, ok := retained[index]; ok {
			t.Fatalf("duplicate attempt %d", index)
		}
		if path := linkedSteps(execution); !slices.Equal(path, want.Paths[index]) {
			t.Fatalf("attempt %d steps %v want %v", index, path, want.Paths[index])
		}
		m := regexp.MustCompile(`stmt assign reply\n\[trace\]\s+eval chain reply -> instance#(\d+)$`).FindStringSubmatch(execution)
		if m == nil || seen[m[1]] {
			t.Fatalf("missing or reused reply on %d", index)
		}
		seen[m[1]] = true
		retained[index] = "Instance(ID: " + m[1] + ")"
		after := lines[i+last:]
		next := slices.IndexFunc(after, func(s string) bool { return strings.HasPrefix(s, "[trace] transition:") })
		if next < 0 || after[next] != "[trace] transition: verifying -> "+want.States[index] {
			t.Fatalf("wrong transition after %d", index)
		}
	}
	for _, state := range states {
		i := attemptIndex(t, state.Subject, `attempt(\d+)::life`, n)
		pins := solver.Pins(state)
		if pins["state"] != want.States[i] || pins["reply"] != retained[i] || retained[i] == "" {
			t.Fatalf("attempt %d retained %v", i, pins)
		}
		delete(retained, i)
	}
}

func slicesCount(lines []string, want string) int {
	count := 0
	for _, line := range lines {
		if line == want {
			count++
		}
	}
	return count
}

func attemptIndex(t *testing.T, text, pattern string, n int) int {
	t.Helper()
	m := regexp.MustCompile(pattern).FindStringSubmatch(text)
	if m == nil {
		t.Fatalf("missing attempt index for %s", pattern)
	}
	i, err := strconv.Atoi(m[1])
	if err != nil || i >= n {
		t.Fatalf("invalid index %s", m[1])
	}
	return i
}
