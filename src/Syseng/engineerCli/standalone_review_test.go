//go:build darwin && arm64 && cgo

package engineerCli

import (
	"context"
	"golang.org/x/sys/unix"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestMain(m *testing.M) {
	if os.Getenv("SYSENG_STANDALONE_REVIEW_CHILD_PROBE") == "1" {
		runtime.LockOSThread()
		if err := RunStandaloneReviewerChild(); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestReviewStandaloneRequiresBothFeatureFlags(t *testing.T) {
	for _, flags := range [][2]string{{"0", "0"}, {"1", "0"}, {"0", "1"}} {
		t.Run(flags[0]+"-"+flags[1], func(t *testing.T) {
			t.Setenv("SYSENG_ENABLE_STANDALONE_DESIGN", flags[0])
			t.Setenv("SYSENG_ENABLE_NATIVE_DESIGN", flags[1])
			decision, err := ReviewStandalone(context.Background(), "project", "stage", "revision", "fingerprint", []bc.SourceFile{{Path: "model.sysml", Contents: "part def Example;"}})
			if err == nil || decision != "" {
				t.Fatalf("ReviewStandalone() = %q, %v; want disabled error", decision, err)
			}
		})
	}
}

func TestStandaloneReviewRejectsNULText(t *testing.T) {
	for name, files := range map[string][]bc.SourceFile{
		"path":     {{Path: "model\x00.sysml", Contents: "part def Example;"}},
		"contents": {{Path: "model.sysml", Contents: "part def Example;\x00"}},
	} {
		t.Run(name, func(t *testing.T) {
			if err := standaloneValidateInput("project", "stage", "revision", "fingerprint", files); err == nil {
				t.Fatal("standaloneValidateInput accepted NUL text")
			}
		})
	}
}

func TestStandaloneReviewerChildRejectsInvalidDigestBeforeUI(t *testing.T) {
	if os.Getenv("SYSENG_RUN_STANDALONE_PROBE") != "1" {
		t.Skip("requires a signed test binary and explicit isolated launch probe")
	}
	if !standaloneDesignEnabled() {
		t.Fatal("standalone design flags are not enabled for the launch probe")
	}
	executable, err := standaloneExecutable()
	if err != nil {
		t.Fatal(err)
	}
	if !standaloneNativeSignedSelf() || !standaloneNativeSignedPID(os.Getpid(), executable) || !standaloneNativeConsoleSession() {
		t.Fatal("launch probe process is not the pinned signed console process")
	}
	parent, child, err := standaloneSocketPair()
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	command := exec.Command(executable, "-test.run=^TestStandaloneReviewerChildRejectsInvalidDigestBeforeUI$")
	command.Env = append(os.Environ(), "SYSENG_STANDALONE_REVIEW_CHILD_PROBE=1")
	command.ExtraFiles = []*os.File{child}
	if err := command.Start(); err != nil {
		_ = child.Close()
		t.Fatal(err)
	}
	_ = child.Close()
	hello := standaloneReviewHello{}
	if err := standaloneReadFrame(parent, &hello); err != nil {
		_ = command.Wait()
		t.Fatalf("read live child identity: %v", err)
	}
	if hello.PID != command.Process.Pid || standaloneNativePeerPID(parent) != command.Process.Pid || !standaloneNativeSignedPID(command.Process.Pid, executable) {
		_ = command.Process.Kill()
		_ = command.Wait()
		t.Fatal("child identity did not match the signed process launched by the test")
	}
	payload := standaloneReviewPayload{Nonce: strings.Repeat("a", 64), Project: "project", Stage: "Architecture", Revision: "revision", Fingerprint: "fingerprint", Files: []bc.SourceFile{{Path: "model/architecture/UC01.sysml", Contents: "part def Example;"}}}
	executableDigest, err := standaloneFileDigest(executable)
	if err != nil {
		_ = command.Process.Kill()
		_ = command.Wait()
		t.Fatal(err)
	}
	request := standaloneReviewRequest{Payload: payload, Digest: strings.Repeat("0", 64), ExecutableDigest: executableDigest}
	if err := standaloneWriteFrame(parent, request); err != nil {
		_ = command.Process.Kill()
		_ = command.Wait()
		t.Fatal(err)
	}
	response := standaloneReviewResponse{}
	if err := standaloneReadFrame(parent, &response); err == nil || err != io.EOF {
		_ = command.Process.Kill()
		_ = command.Wait()
		t.Fatalf("child returned a response for an invalid digest: %v", err)
	}
	if err := command.Wait(); err == nil {
		t.Fatal("child accepted an invalid digest")
	}
}

func TestStandaloneReviewDigestBindsAndPresentsExactInput(t *testing.T) {
	payload := standaloneReviewPayload{
		Nonce:       "nonce-1",
		Project:     "project-1",
		Stage:       "Architecture",
		Revision:    "revision-1",
		Fingerprint: "fingerprint-1",
		Files:       []bc.SourceFile{{Path: "model/architecture/UC01.sysml", Contents: "part def Example {\n    doc /* complete contents */;\n}"}},
	}
	digest, err := standaloneReviewDigest(payload)
	if err != nil {
		t.Fatal(err)
	}
	for name, changed := range map[string]standaloneReviewPayload{
		"project":     func() standaloneReviewPayload { v := payload; v.Project = "project-2"; return v }(),
		"stage":       func() standaloneReviewPayload { v := payload; v.Stage = "Needs"; return v }(),
		"revision":    func() standaloneReviewPayload { v := payload; v.Revision = "revision-2"; return v }(),
		"fingerprint": func() standaloneReviewPayload { v := payload; v.Fingerprint = "fingerprint-2"; return v }(),
		"file path": func() standaloneReviewPayload {
			v := payload
			v.Files = append([]bc.SourceFile(nil), payload.Files...)
			v.Files[0].Path = "other.sysml"
			return v
		}(),
		"file text": func() standaloneReviewPayload {
			v := payload
			v.Files = append([]bc.SourceFile(nil), payload.Files...)
			v.Files[0].Contents += "\n// changed"
			return v
		}(),
	} {
		t.Run(name, func(t *testing.T) {
			changedDigest, err := standaloneReviewDigest(changed)
			if err != nil {
				t.Fatal(err)
			}
			if changedDigest == digest {
				t.Fatalf("digest did not change after changing %s", name)
			}
		})
	}

	presentation := standaloneReviewPresentation(payload, digest)
	for _, want := range []string{"project-1", "Architecture", "revision-1", "fingerprint-1", digest, "OpenSysML validation passed for this draft and its approved inputs.", payload.Files[0].Path, payload.Files[0].Contents} {
		if !strings.Contains(presentation, want) {
			t.Errorf("review presentation omitted %q", want)
		}
	}
}

func TestStandaloneReviewerNoDescriptorInheritance(t *testing.T) {
	parent, child, err := standaloneSocketPair()
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	defer child.Close()
	flags, err := unix.FcntlInt(child.Fd(), unix.F_GETFD, 0)
	if err != nil || flags&unix.FD_CLOEXEC == 0 {
		t.Fatal("unexpected reviewer descriptor inheritance", err)
	}
}
