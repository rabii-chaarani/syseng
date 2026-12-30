package verificationcontrols

import (
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"

	"encoding/json"
	"strings"
	"testing"
)

func TestVerificationVerdicts(t *testing.T) {
	var cases []struct {
		Case, Procedure, Fixture string
		Objects                  []string
		Controls                 []struct{ Name, Args, Verdict string }
	}
	if err := json.Unmarshal([]byte(solver.Read(t, "testdata/controls.json")), &cases); err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, c := range cases {
		subject := "SysengSystem::Syseng"
		source := ""
		if c.Fixture != "" {
			source = solver.Read(t, "testdata/"+c.Fixture)
			subject = "Stage9VerdictFixture::system"
		}
		flags := []string{"-instantiate", subject}
		for _, obj := range c.Objects {
			flags = append(flags, "-instantiate", "Stage9VerdictFixture::"+obj)
		}
		for _, control := range c.Controls {
			total++
			t.Run(c.Case+"/"+control.Name, func(t *testing.T) {
				call := c.Procedure + "(" + control.Args + ") " + subject
				r, exit := run(t, source, append(flags, "-analysis", call)...)
				if err := verify(r, exit, c.Procedure, control.Verdict); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
	if len(cases) != 11 || total != 52 {
		t.Fatalf("got %d cases and %d controls", len(cases), total)
	}
}

func TestRunnerRejections(t *testing.T) {
	const proc = "SysengUC03Verification::VerifyGenerationIsReadOnly"
	const pinJSON = `{"name":"verdict","value":"[VerdictKind::pass]"}`
	const success = `{"exit":0,"checks":[{"subject":"` + proc + `(true, true, false, false)","status":"holds","values":[` + pinJSON + `]}]}`
	r, err := solver.DecodeReport([]byte(success))
	if err != nil {
		t.Fatal(err)
	}
	if err := verify(r, 0, proc, "pass"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, from, to string
		exit           int
	}{
		{"missing report", success, `{"exit":0,"checks":[]}`, 0},
		{"unexpected diagnostic", `"exit"`, `"diagnostics":[{"message":"unexpected warning"}],"exit"`, 0},
		{"unexpected error", `"exit"`, `"errors":["solver error"],"exit"`, 0},
		{"wrong case", proc, "OtherCase", 0},
		{"wrong solver status", "holds", "unresolved", 0},
		{"wrong process exit", success, success, 2},
		{"wrong report exit", `"exit":0`, `"exit":2`, 0},
		{"wrong verdict", "::pass", "::fail", 0},
		{"duplicate verdict", pinJSON, pinJSON + "," + pinJSON, 0},
		{"absent exit", `"exit":0,`, "", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, err := solver.DecodeReport([]byte(strings.Replace(success, c.from, c.to, 1)))
			if err != nil {
				t.Fatal(err)
			}
			if verify(r, c.exit, proc, "pass") == nil {
				t.Fatalf("accepted %s", c.name)
			}
		})
	}
}
