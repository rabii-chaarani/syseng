//go:build uc08_native_qualification

package uc08provider

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"
)

type object = map[string]any
type source struct {
	Path     string `json:"path"`
	Contents string `json:"contents"`
}
type binding struct {
	Exchange map[string]string `json:"exchange"`
	Prepared string            `json:"preparedBindingId"`
	Digest   string            `json:"modelDigest"`
	Scenario string            `json:"scenario"`
}
type input struct {
	Feature string `json:"feature"`
	Type    string `json:"declaredType"`
	Value   object `json:"value"`
}
type request struct {
	Kind      string          `json:"kind"`
	Binding   binding         `json:"binding"`
	Selection json.RawMessage `json:"selection"`
	Sources   []source        `json:"sources"`
	Inputs    []input         `json:"inputs"`
}

const entry = "model/fixture.sysml"

func wire(t *testing.T, v any) []byte {
	t.Helper()
	var data bytes.Buffer
	enc := json.NewEncoder(&data)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}
func launch(t *testing.T, scenario string, sources []source, inputs ...input) request {
	digest := sha256.Sum256(bytes.TrimSuffix(wire(t, sources), []byte("\n")))
	return request{"launch", binding{map[string]string{"invocationId": "invocation", "requestId": "request"}, "binding", fmt.Sprintf("%x", digest), scenario},
		json.RawMessage(`{"scope":{"projectId":"project","snapshotId":"snapshot"},"modelEntry":"model/fixture.sysml"}`), sources, append([]input{}, inputs...)}
}

type record struct {
	frames []object
	status int
	stderr string
}

const timeout = 30 * time.Second

func run(t *testing.T, number int, r request, mode string) record {
	t.Helper()
	binary := os.Getenv("SYSENG_UC08_TEST_PROVIDER")
	if binary == "" {
		t.Fatal("set SYSENG_UC08_TEST_PROVIDER to the built provider")
	}
	cmd := exec.CommandContext(t.Context(), binary)
	if mode != "broken" {
		cmd.Env = append(os.Environ(), "OPENSYSML_LIBRARY_PATH=/absent-uc08-test-library", "OPENSYSML_TOOLS=/absent-uc08-test-tools", "OPENSYSML_ENGINES=/absent-uc08-test-engines")
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr, commands, raw bytes.Buffer
	cmd.Stderr = &stderr
	cmd.WaitDelay = time.Second
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	if mode == "broken" {
		stdout.Close()
	}
	commands.Write(wire(t, r))
	cancel := struct {
		Kind    string  `json:"kind"`
		Binding binding `json:"binding"`
	}{"cancel", r.Binding}
	if mode == "foreign" {
		cancel.Binding.Prepared = "different"
	}
	if mode == "pre" || mode == "foreign" {
		commands.Write(wire(t, cancel))
	}
	if _, err := stdin.Write(commands.Bytes()); err != nil {
		t.Fatal(err)
	}
	pending := mode == "cancel" || mode == "kill"
	if !pending {
		stdin.Close()
	}
	var result record
	if mode != "broken" {
		reader := bufio.NewReader(stdout)
		pipe, ok := stdout.(*os.File)
		if !ok {
			t.Fatal("provider stdout must be a pipe")
		}
		var expected object
		if err := json.Unmarshal(wire(t, r.Binding), &expected); err != nil {
			t.Fatal(err)
		}
		for {
			if err := pipe.SetReadDeadline(time.Now().Add(timeout)); err != nil {
				t.Fatal(err)
			}
			line, err := reader.ReadBytes('\n')
			if err == io.EOF && len(line) == 0 {
				break
			}
			if err != nil {
				t.Fatalf("incomplete provider frame: %q: %v", line, err)
			}
			if !utf8.Valid(line) {
				t.Fatal("invalid UTF-8 in provider frame")
			}
			raw.Write(line)
			var f object
			if err := json.Unmarshal(line, &f); err != nil {
				t.Fatal(err)
			}
			result.frames = append(result.frames, f)
			if f["sequence"] != float64(len(result.frames)) || !reflect.DeepEqual(f["binding"], expected) {
				t.Fatal("wrong frame identity", f)
			}
			observation, _ := f["observation"].(object)
			if pending && observation["kind"] == "assignment" {
				if mode == "kill" {
					if err := cmd.Process.Kill(); err != nil {
						t.Fatal(err)
					}
				} else {
					line := wire(t, cancel)
					commands.Write(line)
					if _, err := stdin.Write(line); err != nil {
						t.Fatal(err)
					}
				}
				stdin.Close()
				pending = false
			}
		}
	}
	if pending {
		t.Fatal("provider never reached the assignment")
	}
	expired := make(chan struct{})
	timer := time.AfterFunc(timeout, func() { close(expired); cmd.Process.Kill() })
	err = cmd.Wait()
	if !timer.Stop() {
		<-expired
		t.Fatal("provider did not exit within 30 seconds")
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	result.status = cmd.ProcessState.ExitCode()
	if status, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		result.status = -int(status.Signal())
	}
	result.stderr = stderr.String()
	if dir := os.Getenv("SYSENG_UC08_NATIVE_EVIDENCE_DIR"); dir != "" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		for ext, b := range map[string][]byte{"launch.jsonl": commands.Bytes(), "stdout.jsonl": raw.Bytes(), "stderr.log": stderr.Bytes(), "status": []byte(fmt.Sprintln(result.status))} {
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%02d.%s", number, ext)), b, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	if mode != "broken" && !utf8.Valid(stderr.Bytes()) {
		t.Fatal("invalid UTF-8 in provider diagnostics")
	}
	return result
}
func receipt(t *testing.T, r record, kind string) []object {
	t.Helper()
	f := r.frames
	if r.status != 0 || len(f) == 0 || f[len(f)-1]["kind"] != kind {
		t.Fatalf("expected %s: %+v", kind, r)
	}
	if kind == "interrupted" || kind == "notStarted" {
		reason, _ := f[len(f)-1]["reason"].(string)
		if strings.TrimSpace(reason) == "" {
			t.Fatal("missing reason", f)
		}
	}
	if kind == "notStarted" {
		if len(f) != 1 {
			t.Fatal(f)
		}
		return nil
	}
	if len(f) < 2 || f[0]["kind"] != "admitted" {
		t.Fatal(f)
	}
	var obs []object
	for _, frame := range f[1 : len(f)-1] {
		v, ok := frame["observation"].(object)
		if frame["kind"] != "observed" || !ok {
			t.Fatal(frame)
		}
		obs = append(obs, v)
	}
	return obs
}
