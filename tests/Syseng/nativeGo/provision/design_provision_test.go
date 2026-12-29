package provision_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type commandRecord struct {
	Argv                 []string `json:"argv"`
	Check                bool     `json:"check"`
	CWD                  string   `json:"cwd"`
	BinaryContentsAtCall string   `json:"binaryContentsAtCall"`
}

func TestPrepareCodexExaminationProvision(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatalf("Python interpreter required to exercise the production provision function: %v", err)
	}
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate provision test")
	}
	repository := filepath.Clean(filepath.Join(filepath.Dir(source), "../../../../"))
	production := filepath.Join(repository, "scripts", "prepare-codex-examination.py")
	for _, enabled := range []bool{false, true} {
		t.Run(fmt.Sprintf("design_review_%t", enabled), func(t *testing.T) {
			root := t.TempDir()
			destination := filepath.Join(root, "install")
			calls := nativeProvisionCalls(t, python, production, destination, enabled)
			wantCalls := 1
			if enabled {
				wantCalls = 3
			}
			if len(calls) != wantCalls {
				t.Fatalf("subprocess calls = %d, want %d: %v", len(calls), wantCalls, calls)
			}
			build := calls[0]
			if !build.Check || len(build.Argv) < 8 || build.Argv[0] != "go" || build.Argv[1] != "build" || build.Argv[2] != "-mod=readonly" || !hasArgument(build.Argv, "-ldflags") {
				t.Fatalf("build command = %+v", build)
			}
			outputIndex := argumentIndex(build.Argv, "-o")
			if outputIndex < 0 || outputIndex+1 >= len(build.Argv) || filepath.Base(build.Argv[outputIndex+1]) != "syseng" || build.CWD != repository {
				t.Fatalf("build output/cwd = %+v", build)
			}
			if enabled {
				sign, verify := calls[1], calls[2]
				identityIndex := argumentIndex(sign.Argv, "-i")
				if !sign.Check || !verify.Check || sign.Argv[0] != "/usr/bin/codesign" || verify.Argv[0] != "/usr/bin/codesign" || identityIndex < 0 || identityIndex+1 >= len(sign.Argv) || sign.Argv[identityIndex+1] != "local.syseng.uc01.design" || !hasArgument(sign.Argv, "--timestamp=none") || !hasArgument(verify.Argv, "--verify") || !hasArgument(verify.Argv, "--strict") {
					t.Fatalf("design signing commands = %+v %+v", sign, verify)
				}
				if verify.BinaryContentsAtCall != "signed" {
					t.Fatalf("bytes at codesign verification = %q, want signed", verify.BinaryContentsAtCall)
				}
			}
			binary := filepath.Join(destination, "syseng")
			wantBinary := []byte("binary")
			if enabled {
				wantBinary = []byte("signed")
			}
			contents, err := os.ReadFile(binary)
			if err != nil || !bytes.Equal(contents, wantBinary) {
				t.Fatalf("mocked binary contents = %q, %v", contents, err)
			}
			checksum, err := os.ReadFile(filepath.Join(destination, "SHA256SUMS"))
			if err != nil {
				t.Fatal(err)
			}
			wantHash := sha256.Sum256(wantBinary)
			if lines := strings.Split(strings.TrimSpace(string(checksum)), "\n"); len(lines) != 2 || !strings.HasPrefix(lines[0], hex.EncodeToString(wantHash[:])+"  syseng") {
				t.Fatalf("SHA256SUMS = %q", checksum)
			}
			info, err := os.Stat(filepath.Join(destination, "project.json"))
			if err != nil || info.Mode().Perm() != 0o400 {
				t.Fatalf("project config mode = %v, %v", info, err)
			}
			if info, err := os.Stat(filepath.Join(destination, "scratch")); err != nil || info.Mode().Perm()&0o077 != 0 {
				t.Fatalf("scratch mode = %v, %v", info, err)
			}
		})
	}
}

func nativeProvisionCalls(t *testing.T, python, production, destination string, designReview bool) []commandRecord {
	t.Helper()
	module := `import json, runpy, sys
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import patch

production = runpy.run_path(sys.argv[1])
dest = Path(sys.argv[2])
enabled = sys.argv[3] == "true"
args = SimpleNamespace(output=dest, go="go", sysml="sysml", git_dir="repo", project="test",
                       commit="abc", scope="cli", design_review=enabled)
calls = []
def fake_run(argv, **kwargs):
    binary = dest / "syseng"
    contents = binary.read_bytes().decode() if binary.exists() else ""
    calls.append({"argv": [str(value) for value in argv], "check": kwargs.get("check"),
                  "cwd": str(kwargs.get("cwd", "")), "binaryContentsAtCall": contents})
    if argv[0] == "go":
        binary.write_bytes(b"binary")
    elif "--verify" not in argv:
        binary.write_bytes(b"signed")
with patch("subprocess.run", side_effect=fake_run):
    production["provision"](args, {})
print(json.dumps(calls))
`
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, python, "-I", "-c", module, production, destination, fmt.Sprint(designReview))
	command.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + filepath.Dir(destination), "TMPDIR=" + filepath.Dir(destination)}
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("isolated production provision call: %v\n%s", err, output)
	}
	lines := bytes.Split(bytes.TrimSpace(output), []byte("\n"))
	var calls []commandRecord
	if len(lines) == 0 || json.Unmarshal(lines[len(lines)-1], &calls) != nil {
		t.Fatalf("provision harness output: %s", output)
	}
	return calls
}

func hasArgument(args []string, wanted string) bool { return argumentIndex(args, wanted) >= 0 }

func argumentIndex(args []string, wanted string) int {
	for i, arg := range args {
		if arg == wanted {
			return i
		}
	}
	return -1
}
