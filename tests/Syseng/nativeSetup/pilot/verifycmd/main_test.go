//go:build unix

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const pinnedHelp = "usage: verify.py [-h] [--build BUILD]\n\nBuild and inspect a one-shot, no-grant macOS system transport rehearsal.\n\noptional arguments:\n  -h, --help     show this help message and exit\n  --build BUILD\n"

const pinnedUnknownArgument = "usage: verify.py [-h] [--build BUILD]\nverify.py: error: unrecognized arguments: --unknown\n"
const pinnedMissingBuildArgument = "usage: verify.py [-h] [--build BUILD]\nverify.py: error: argument --build: expected one argument\n"
const pinnedJobSHA256 = "4fca9df675946a9342351ed545932b6d7ec98ce222dc7c808adeeaf901c4093f"

func TestJobPlistMatchesPinnedPythonFixture(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("testdata", "job.plist"))
	if err != nil {
		t.Fatal(err)
	}
	if got := digest(fixture); got != pinnedJobSHA256 {
		t.Fatalf("job plist fixture SHA-256 %s want %s", got, pinnedJobSHA256)
	}
	if !bytes.Equal(jobPlist(), fixture) {
		t.Fatalf("Go plist differs from pinned Python bytes:\nGo: %q\nFixture: %q", jobPlist(), fixture)
	}
}

func TestCLIHelpOutput(t *testing.T) {
	root := repositoryRoot()
	template := filepath.Join(root, filepath.FromSlash(qualifyScript))
	var stdout, stderr bytes.Buffer
	if code := command([]string{"--help"}, root, template, &stdout, &stderr, nil); code != 0 || stderr.Len() != 0 {
		t.Fatalf("Go help returned %d: %s", code, stderr.String())
	}
	if stdout.String() != pinnedHelp {
		t.Fatalf("CLI help %q want %q", stdout.String(), pinnedHelp)
	}
}

func TestNoArgumentCommandOnlyInspectsTemplate(t *testing.T) {
	root := repositoryRoot()
	template := filepath.Join(root, filepath.FromSlash(qualifyScript))
	called := false
	var stdout, stderr bytes.Buffer
	code := command(nil, root, template, &stdout, &stderr, func(string) error {
		called = true
		return fmt.Errorf("build must not run")
	})
	if code != 0 || called || stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("no-build verification: code=%d called=%t stdout=%q stderr=%q", code, called, stdout.String(), stderr.String())
	}
}

func TestBuildFlagStopsAtTemplateRejectionBeforeEffects(t *testing.T) {
	root := repositoryRoot()
	directory := t.TempDir()
	template := filepath.Join(directory, "qualify.sh")
	if err := os.WriteFile(template, []byte("#!/bin/sh\n# @stage@\n"), 0600); err != nil {
		t.Fatal(err)
	}
	stage := filepath.Join(directory, "build")
	for _, args := range [][]string{{"--build", stage}, {"--build=" + stage}} {
		called := false
		var stdout, stderr bytes.Buffer
		code := command(args, root, template, &stdout, &stderr, func(string) error {
			called = true
			return nil
		})
		if code != 1 || called || stdout.Len() != 0 || !strings.Contains(stderr.String(), "missing or duplicate input pin for bootstrap") {
			t.Fatalf("rejected build %v: code=%d called=%t stdout=%q stderr=%q", args, code, called, stdout.String(), stderr.String())
		}
		if _, err := os.Stat(stage); !os.IsNotExist(err) {
			t.Fatalf("build staging path was touched: %v", err)
		}
	}
}

func TestInspectTemplateDiagnostics(t *testing.T) {
	valid := validTemplate()
	for _, test := range []struct {
		name, source string
		want         string
	}{
		{"valid", valid, ""},
		{"missing file", "", "No reviewed system rehearsal installer"},
		{"missing input", strings.Replace(valid, "# @bootstrap@\n", "", 1), "missing or duplicate input pin for bootstrap"},
		{"duplicate role pin", valid + "# @bootstrap@\n", "missing or duplicate input pin for bootstrap"},
		{"missing stage", strings.Replace(valid, "# @stage@\n", "", 1), "installer must name one staging directory"},
		{"duplicate stage", valid + "# @stage@\n", "installer must name one staging directory"},
		{"missing verification", strings.Replace(valid, "# SYSENG_PILOT_VERIFIED\n", "", 1), "missing verification or teardown"},
		{"missing teardown", strings.Replace(valid, "bootout\n", "", 1), "missing verification or teardown"},
		{"invalid shell", valid + "if then\n", "Command '['/bin/sh', '-n',"},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "qualify.sh")
			if test.name != "missing file" {
				if err := os.WriteFile(path, []byte(test.source), 0600); err != nil {
					t.Fatal(err)
				}
			}
			err := inspectTemplate(path)
			if test.want == "" {
				if err != nil {
					t.Fatalf("valid template rejected: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("template error %v want %q", err, test.want)
			}
		})
	}
}

func TestResolvePathFollowsNearestExistingSymlinkAncestor(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "alias")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	got, err := resolvePath(filepath.Join(link, "missing", "stage"))
	resolvedTarget, resolveErr := filepath.EvalSymlinks(target)
	if resolveErr != nil {
		t.Fatal(resolveErr)
	}
	want := filepath.Join(resolvedTarget, "missing", "stage")
	if err != nil || got != want {
		t.Fatalf("resolved %q, %v; want %q", got, err, want)
	}
}

func TestResolvePathProcessesParentAfterSymlinkExpansion(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "target", "nested")
	if err := os.MkdirAll(nested, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(nested, link); err != nil {
		t.Fatal(err)
	}
	input := link + string(os.PathSeparator) + ".." + string(os.PathSeparator) + "stage"
	got, err := resolvePath(input)
	resolvedRoot, resolveErr := filepath.EvalSymlinks(root)
	if resolveErr != nil {
		t.Fatal(resolveErr)
	}
	want := filepath.Join(resolvedRoot, "target", "stage")
	if err != nil || got != want {
		t.Fatalf("resolved %q, %v; want %q", got, err, want)
	}
}

func TestResolvePathRejectsEscapeFromPrivateTemporaryRoot(t *testing.T) {
	if _, err := os.Stat("/private/tmp"); err != nil {
		t.Skip("stage containment is defined under /private/tmp")
	}
	root, err := os.MkdirTemp("/private/tmp", "verifycmd-resolve-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	link := filepath.Join(root, "alias")
	if err := os.Symlink("/private/tmp", link); err != nil {
		t.Fatal(err)
	}
	input := link + "/../stage"
	if !stagePattern(filepath.Clean(input)) {
		t.Fatal("fixture must appear confined before resolving the link")
	}
	resolved, err := resolvePath(input)
	if err != nil {
		t.Fatal(err)
	}
	if stagePattern(resolved) {
		t.Fatalf("accepted staging path outside /private/tmp: %s", resolved)
	}
}

func TestResolvePathRejectsDanglingLinksAndNonMissingErrors(t *testing.T) {
	root := t.TempDir()
	dangling := filepath.Join(root, "dangling")
	if err := os.Symlink(filepath.Join(root, "missing"), dangling); err != nil {
		t.Fatal(err)
	}
	if _, err := resolvePath(filepath.Join(dangling, "stage")); err == nil {
		t.Fatal("resolved through a dangling symlink")
	}
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := resolvePath(filepath.Join(file, "stage")); err == nil {
		t.Fatal("ignored a non-ENOENT path error")
	}
}

func TestBadArgumentsMatchArgparse(t *testing.T) {
	root := repositoryRoot()
	template := filepath.Join(root, filepath.FromSlash(qualifyScript))
	for _, test := range []struct {
		name, want string
		args       []string
	}{{"unknown", pinnedUnknownArgument, []string{"--unknown"}}, {"missing build", pinnedMissingBuildArgument, []string{"--build"}}} {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := command(test.args, root, template, &stdout, &stderr, nil); code != 2 {
				t.Fatalf("Go parser exit %d", code)
			}
			if stdout.Len() != 0 || stderr.String() != test.want {
				t.Fatalf("CLI parse diagnostic stdout=%q stderr=%q want %q", stdout.String(), stderr.String(), test.want)
			}
		})
	}
}

func validTemplate() string {
	return "#!/bin/sh\n# @bootstrap@\n# @controller@\n# @broker@\n# @host@\n# @adapter@\n# @job.plist@\n# @stage@\n# SYSENG_PILOT_VERIFIED\nbootout\n"
}
