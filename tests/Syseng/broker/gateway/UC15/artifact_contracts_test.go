package verification_test

import (
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const contractModel = `package Api {
 abstract calc def Bounds {
 in attribute low : ScalarValues::Real;
 in attribute high : ScalarValues::Real;
 return attribute valid : ScalarValues::Boolean;
 }
}`

func TestArtifactContractBlockers(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	for _, tc := range []struct{ model, lang string }{
		{"package Api { action def main; }", "Rust"},
		{"package Api { calc def Concrete { return attribute n : ScalarValues::Integer; 42 } }", "Go"},
		{contractModel + " package Other { action def Act; }", "JavaScript"},
		{"package Nothing {}", "TypeScript"},
		{"package Bad {", "Go"},
		{contractModel, "Unknown"},
	} {
		got, err := runSetup(t, setupAdapter(t, tc.model), api.GenerateSource{Model: setupSelection, TargetLanguage: tc.lang}, 0)
		if err != nil {
			t.Fatalf("%s %q: %v", tc.lang, tc.model, err)
		}
		r := got.(api.SourceGenerationReply)
		if len(r.Files)+len(r.ReturnedFiles) != 0 || len(r.Blockers)+len(r.UnresolvedDependencies) == 0 {
			t.Fatalf("%s: %+v", tc.model, r)
		}
	}
}

const scriptSignature = "export declare function Bounds(low: number, high: number): boolean;\n"

func TestArtifactContractDelivery(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	a := setupAdapter(t, contractModel)
	for _, tc := range []struct{ lang, path, contents string }{
		{"Go", "Api/Bounds.go", "package Api\n\ntype Bounds interface {\n\tBounds(low float64, high float64) bool\n}\n"},
		{"Rust", "Api/Bounds.rs", "pub trait Bounds {\n    fn Bounds(low: f64, high: f64) -> bool;\n}\n"},
		{"TypeScript", "Api/Bounds.d.ts", scriptSignature},
		{"JavaScript", "Api/Bounds.d.mts", scriptSignature},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			q := api.GenerateSource{Model: setupSelection, TargetLanguage: tc.lang}
			got, err := runSetup(t, a, q, 0)
			if err != nil {
				t.Fatal(err)
			}
			r := got.(api.SourceGenerationReply)
			if r.Incomplete || r.ReplyLanguage == nil || *r.ReplyLanguage != tc.lang || len(r.Blockers)+len(r.UnresolvedDependencies) != 0 || !slices.Equal(r.RemainingImplementation, []string{tc.path}) || !slices.Equal(r.ReturnedFiles, []string{tc.path}) || len(r.Files) != 1 || r.Files[0].Path != tc.path || r.Files[0].Contents != tc.contents {
				t.Fatalf("unexpected contract: %+v", r)
			}
			compileContract(t, tc.lang, r.Files[0].Path, r.Files[0].Contents)
		})
	}
}

func compileContract(t *testing.T, lang, path, content string) {
	t.Helper()
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	name := filepath.Base(path)
	write(name, content)
	var args []string
	switch lang {
	case "Go":
		write("consumer.go", "package Api\nvar _ func(Bounds,float64,float64) bool = Bounds.Bounds\n")
		args = []string{"go", "test", name, "consumer.go"}
	case "Rust":
		args = []string{"rustc", "--edition=2021", "--crate-type=lib", "--emit=metadata", name}
	default:
		ext := ".js"
		if lang == "JavaScript" {
			ext = ".mjs"
		}
		write("consumer.mts", "import { Bounds } from './Bounds"+ext+"';\nconst ok: boolean = Bounds(0, 1);\n// @ts-expect-error\nBounds('bad', 2);\n")
		args = []string{"tsc", "--noEmit", "--strict", "--target", "ES2022", "--module", "NodeNext", "consumer.mts"}
	}
	t.Run("consumer", func(t *testing.T) {
		if _, err := exec.LookPath(args[0]); err != nil && lang != "Go" {
			t.Skipf("%s unavailable", args[0])
		}
		cmd := exec.CommandContext(t.Context(), args[0], args[1:]...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", strings.Join(args, " "), err, out)
		}
	})
}

func TestArtifactContractPartition(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	for _, tc := range []struct {
		extra string
		want  []string
		gap   bool
	}{
		{strings.Replace(contractModel, "Api", "Peers", 1), []string{"Api/Bounds.go", "Peers/Bounds.go"}, false},
		{strings.Replace(contractModel, "Api", "api", 1), nil, true},
		{`package Peers { abstract calc def Batch { in attribute values : ScalarValues::Real[*]; return attribute valid : ScalarValues::Boolean; } }`, []string{"Api/Bounds.go"}, true},
	} {
		r, err := runSetup(t, setupAdapter(t, contractModel+tc.extra), api.GenerateSource{Model: setupSelection, TargetLanguage: "Go"}, 0)
		if err != nil {
			t.Fatal(err)
		}
		reply := r.(api.SourceGenerationReply)
		if reply.Incomplete != (tc.gap && len(tc.want) > 0) || !slices.Equal(reply.ReturnedFiles, tc.want) || len(reply.Files) != len(tc.want) || (len(reply.UnresolvedDependencies) > 0) != tc.gap {
			t.Errorf("extra %q: %+v", tc.extra, reply)
		}
	}
}

func TestArtifactContractBoundDependency(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	model := contractModel + `
 package Peers {
 abstract calc def Batch {
 in attribute values : ScalarValues::Real[*];
 return attribute valid : ScalarValues::Boolean;
 }
 abstract calc def Client { return attribute ok : ScalarValues::Boolean; }
 dependency from Api::Bounds to Batch;
 dependency from Client to Api::Bounds;
 }`
	peer := strings.Replace(contractModel, "Api", "Safe", 1)
	q := api.GenerateSource{Model: setupSelection, TargetLanguage: "Go"}
	for _, tc := range []struct {
		name, src string
		paths     []string
		gap       bool
	}{
		{"blocked", model, nil, true},
		{"partial", model + peer, []string{"Safe/Bounds.go"}, true},
		{"corrected", strings.Replace(model, "[*]", "", 1), []string{"Api/Bounds.go", "Peers/Batch.go", "Peers/Client.go"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := runSetup(t, setupAdapter(t, tc.src), q, 0)
			if err != nil {
				t.Fatal(err)
			}
			r := got.(api.SourceGenerationReply)
			if r.Incomplete != (tc.gap && len(tc.paths) > 0) || !slices.Equal(r.ReturnedFiles, tc.paths) || !slices.Equal(r.RemainingImplementation, tc.paths) || len(r.Files) != len(tc.paths) {
				t.Fatalf("dependency delivery: %+v", r)
			}
			if !tc.gap {
				if len(r.AffectedParts)+len(r.UnresolvedDependencies) != 0 {
					t.Fatal("stale dependencies", r)
				}
				return
			}
			gaps := strings.Join(r.UnresolvedDependencies, " ")
			if !slices.Equal(r.AffectedParts, []string{"Api::Bounds", "Peers::Batch", "Peers::Client"}) || !strings.Contains(gaps, "Peers::Batch") || !strings.Contains(gaps, "Api::Bounds") {
				t.Fatal("dependency provenance", r)
			}
		})
	}
}

func TestArtifactContractShadowing(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	for _, tc := range []struct{ lang, model string }{
		{"Rust", `package Api { abstract calc def String { return attribute value : ScalarValues::String; } }`},
		{"TypeScript", `package Api { abstract calc def Bound { in attribute 'this' : ScalarValues::Real; return attribute ok : ScalarValues::Boolean; } }`},
	} {
		got, err := runSetup(t, setupAdapter(t, tc.model), api.GenerateSource{Model: setupSelection, TargetLanguage: tc.lang}, 0)
		if err != nil {
			t.Fatal(err)
		}
		r := got.(api.SourceGenerationReply)
		if len(r.Files) > 0 || len(r.Blockers) == 0 {
			t.Errorf("unsafe target name for %s: %+v", tc.lang, r)
		}
	}
}

func TestArtifactSetupPathLimits(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	for _, n := range []int{255, 256} {
		name := strings.Repeat("P", n)
		namespace, err := runSetup(t, setupAdapter(t, strings.Replace(contractModel, "Api", name, 1)), api.GenerateSource{Model: setupSelection, TargetLanguage: "Go"}, 0)
		if err != nil {
			t.Fatal(err)
		}
		if (len(namespace.(api.SourceGenerationReply).Files) == 1) != (n == 255) {
			t.Errorf("unexpected namespace acceptance at %d", n)
		}
		got, err := runSetup(t, setupAdapter(t, "package Api { part "+name+"; }"), api.GenerateScaffold{Model: setupSelection}, 0)
		if err != nil {
			t.Fatal(err)
		}
		layout := got.(api.ScaffoldReply)
		if (layout.Scaffold != nil) != (n == 255) || (layout.Blocker != nil) != (n > 255) {
			t.Errorf("scaffold segment length %d: %+v", n, layout)
		}
		for _, tc := range []struct{ lang, suffix string }{{"Go", ".go"}, {"Rust", ".rs"}, {"TypeScript", ".d.ts"}, {"JavaScript", ".d.mts"}} {
			source := strings.Replace(contractModel, "Bounds", name[:n-len(tc.suffix)], 1)
			reply, err := runSetup(t, setupAdapter(t, source), api.GenerateSource{Model: setupSelection, TargetLanguage: tc.lang}, 0)
			if err != nil {
				t.Fatal(err)
			}
			r := reply.(api.SourceGenerationReply)
			if (len(r.Files) == 1) != (n == 255) || (len(r.Blockers) > 0) != (n > 255) {
				t.Errorf("%s filename length %d produced %d files and blockers %v", tc.lang, n, len(r.Files), r.Blockers)
			}
		}
	}
}

func TestArtifactContractGapDiagnostics(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	for model, want := range map[string]string{contractModel + " package Events { action work { action inner; } }": "Events::work", "package Broken {": "model/entry.sysml"} {
		got, err := runSetup(t, setupAdapter(t, model), api.GenerateSource{Model: setupSelection, TargetLanguage: "Go"}, 0)
		if err != nil {
			t.Fatal(err)
		}
		r := got.(api.SourceGenerationReply)
		gaps := strings.Join(r.UnresolvedDependencies, " ")
		if len(r.Files) != 0 || !strings.Contains(gaps, want) || strings.Contains(gaps, "owning namespaces") || strings.Contains(gaps, "unsafe or unqualified") {
			t.Errorf("misleading diagnostic: %s", gaps)
		}
	}
}
