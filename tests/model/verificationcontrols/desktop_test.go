package verificationcontrols

import "testing"

func TestDesktopQualification(t *testing.T) {
	const subject = "SysengSystem::Syseng"
	const procedure = "SysengDesktopQualification::QualifyNativeDesktop"
	cases := []struct{ name, args, want string }{
		{"complete passing evidence", "true, 3, 3, 0", "pass"},
		{"observed failure amid missing evidence", "false, 3, 1, 1", "fail"},
		{"incomplete observations", "true, 3, 2, 0", "pending"},
		{"unconfirmed inventory with passing observations", "false, 3, 3, 0", "pending"},
		{"empty required inventory", "true, 0, 0, 0", "pending"},
		{"omitted evidence", "", "pending"},
	}
	flags := []string{"-instantiate", subject}
	for _, c := range cases {
		flags = append(flags, "-analysis", procedure+"("+c.args+") "+subject)
	}
	r, exit := run(t, "", flags...)
	if exit != 0 || r.Exit == nil || *r.Exit != 0 || len(r.Diagnostics)+len(r.Errors) != 0 || len(r.Checks) != len(cases) {
		t.Fatalf("sysml exit %d, checks %d, diagnostics %s errors %s", exit, len(r.Checks), r.Diagnostics, r.Errors)
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := r.Checks[i]
			count := 0
			for _, p := range result.Values {
				if p.Name == "verdict" {
					count++
					if p.Value != "[QualificationVerdict::"+c.want+"]" {
						t.Fatalf("expected %s, got %s", c.want, p.Value)
					}
				}
			}
			if count != 1 || result.Status != "holds" {
				t.Fatalf("unexpected result %+v", result)
			}
		})
	}
}
