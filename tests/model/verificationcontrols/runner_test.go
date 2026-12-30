package verificationcontrols

import (
	"fmt"
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
	"strings"
	"testing"
)

type check = solver.Check
type report = solver.Report

func run(t *testing.T, source string, flags ...string) (report, int) {
	t.Helper()
	return execute(t, source, flags, nil)
}

func execute(t *testing.T, source string, flags, extra []string) (report, int) {
	t.Helper()
	return solver.RunInputs(t, source, flags, append([]string{"../../model"}, extra...))
}
func verify(r report, exit int, procedure, verdict string) error {
	want, ok := map[string]struct {
		status string
		code   int
	}{"pass": {"holds", 0}, "fail": {"fails", 1}, "inconclusive": {"unresolved", 2}}[verdict]
	if r.Exit == nil {
		return fmt.Errorf("%s missing report exit", procedure)
	}
	if !ok || *r.Exit != want.code || exit != want.code || len(r.Diagnostics)+len(r.Errors) != 0 || len(r.Checks) != 1 {
		return fmt.Errorf("%s expected %s (%s, exit %d), got process %d, report %d, checks %d, diagnostics %s errors %s", procedure, verdict, want.status, want.code, exit, *r.Exit, len(r.Checks), r.Diagnostics, r.Errors)
	}
	c := r.Checks[0]
	name, _, _ := strings.Cut(c.Subject, "(")
	var values []string
	for _, p := range c.Values {
		if p.Name == "verdict" {
			values = append(values, p.Value)
		}
	}
	if name != procedure || c.Status != want.status || len(values) != 1 || values[0] != "[VerdictKind::"+verdict+"]" {
		return fmt.Errorf("%s expected %s (%s), got %s %s %v", procedure, verdict, want.status, name, c.Status, values)
	}
	return nil
}
