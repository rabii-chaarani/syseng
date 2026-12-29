package owner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExactPass(t *testing.T) {
	const pass = `{"Package":"p","Test":"TestRun/complete","Action":"pass"}`
	check := func(data string) error { return requirePass(data, "p", "TestRun/complete") }
	if err := check(pass); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", pass + "\n" + pass, strings.Replace(pass, `"p"`, `"other"`, 1), strings.Replace(pass, "/complete", "", 1), strings.Replace(pass, "pass", "skip", 1), strings.Replace(pass, "pass", "fail", 1) + "\n" + pass} {
		if check(bad) == nil {
			t.Error(bad)
		}
	}
}
func TestCoverageBlock(t *testing.T) {
	const hit = "pkg/owner.go:7.2,10.3 1 1"
	check := func(row string) (int, error) { return hits("mode: count\n"+row, "pkg/owner.go", 8, 3) }
	if count, err := check(hit); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	for _, bad := range []string{"", hit + "\n" + hit, hit[:len(hit)-1] + "0", strings.Replace(hit, "owner", "other", 1), strings.Replace(hit, "7.2", "8.4", 1), strings.Replace(hit, "10.3", "8.3", 1)} {
		if _, err := check(bad); err == nil {
			t.Error(bad)
		}
	}
}

func testRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root
}
func put(t *testing.T, root, path, data string) {
	t.Helper()
	full := filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(full), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestManagedOverlay(t *testing.T) {
	root := testRoot(t)
	var name string
	for _, stem := range []string{"initializer", "controls"} {
		name = "tests/Syseng/broker/managed/" + stem + ".go.txt"
		b, err := os.ReadFile(filepath.Join("../../../..", name))
		if err != nil {
			t.Fatal(err)
		}
		put(t, root, name, string(b))
	}
	replacements, err := overlay(root)
	if err != nil || len(replacements) != 2 {
		t.Fatal(replacements, err)
	}
	put(t, root, name, "changed")
	if _, err := overlay(root); err == nil {
		t.Fatal("accepted changed overlay")
	}
}

func TestExactOperation(t *testing.T) {
	root := testRoot(t)
	const path = broker + "/owner.go"
	const prefix = "package owner\nfunc run() {\n"
	const profile = "mode: count\n" + module + path + ":3.2,3.11 1 1"
	for _, body := range []string{"\tobserve()", "\tother()", "\tobserve()\n\tobserve()", "// observe()"} {
		put(t, root, path, prefix+body+"\n}\n")
		proof, err := operation(root, profile, "owner.go", "observe()")
		if body == "\tobserve()" {
			if err != nil || proof.Line != 3 {
				t.Fatal(proof, err)
			}
		} else if err == nil {
			t.Error(body)
		}
	}
}
func TestConditionDoesNotProveReturn(t *testing.T) {
	root := testRoot(t)
	const path = broker + "/owner.go"
	put(t, root, path, "package owner\nfunc run() {\n\tif blocked {\n\t\treturn\n\t}\n}\n")
	const key = module + path + ":"
	const header = "mode: count\n" + key + "3.2,3.14 1 1\n" + key + "4.3,5.2 1 "
	const statement = "if blocked {\nreturn"
	if _, err := operation(root, header+"0", "owner.go", statement); err == nil {
		t.Fatal("credited condition")
	}
	proof, err := operation(root, header+"1", "owner.go", statement)
	if err != nil || proof.Line != 4 {
		t.Fatal(proof, err)
	}
}

func TestExplicitSysML(t *testing.T) {
	root := testRoot(t)
	tool := filepath.Join(root, "pinned-cli")
	if err := os.WriteFile(tool, nil, 0700); err != nil {
		t.Fatal(err)
	}
	sentinel := errors.New("verified selection")
	run := Runner{Root: root, Go: "go", SysML: tool, start: func(_ context.Context, args, env []string) (string, error) {
		var path string
		for _, item := range env {
			if strings.HasPrefix(item, "PATH=") {
				path = strings.TrimPrefix(item, "PATH=")
			}
		}
		first := filepath.SplitList(path)[0]
		a, err := os.Stat(filepath.Join(first, "sysml"))
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.Stat(tool)
		if err != nil || !os.SameFile(a, b) {
			t.Fatal("wrong CLI")
		}
		return "", sentinel
	}}
	if _, err := run.runCase(t.Context(), "src", "TestRun", []string{"src"}, nil); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
}
