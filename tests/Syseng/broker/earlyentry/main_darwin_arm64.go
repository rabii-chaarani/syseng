// Command earlyentry checks independent simulator readiness against an admitted profile.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
	"unicode/utf8"
)

const tool = "/opt/homebrew/bin/sysml"
const scenario = "UC01ProbeEntry::Quick"
const toolSHA = "fd1619dd5f68586709e543d39d1f6cd7bbfcfdd6d38f1169325acf07e9d380fe"
const graphSHA = "f90a7834a75ef1cc699be5db6e8184b9c99ec9ffbec8d433a2e437c4878797a4"
const fixtures = "tests/Syseng/broker/testdata/early"

type evidence struct {
	PID         int               `json:"pid"`
	Scenario    string            `json:"scenario"`
	Graph       string            `json:"graph"`
	Trace       string            `json:"trace"`
	Fingerprint string            `json:"fingerprint"`
	Files       map[string]string `json:"files"`
	Result      int               `json:"result"`
}

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func manifest(root string) (map[string]string, error) {
	files, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	hashes := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(root, f.Name()))
		if err != nil {
			return nil, err
		}
		hashes[f.Name()] = digest(b)
	}
	return hashes, nil
}

func fingerprint(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "Entry.sysml"))
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	err = encoder.Encode([]struct {
		Path     string `json:"path"`
		Contents string `json:"contents"`
	}{{"Entry.sysml", string(data)}})
	return digest(bytes.TrimSuffix(b.Bytes(), []byte("\n"))), err
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: earlyentry PROFILE NEW_EVIDENCE_DIRECTORY")
		os.Exit(2)
	}
	if err := qualify(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func qualify(profile, dest string) error {
	if err := os.Mkdir(dest, 0700); err != nil {
		return err
	}
	binary, err := os.ReadFile(tool)
	if err != nil || digest(binary) != toolSHA {
		return fmt.Errorf("unreviewed simulator")
	}
	expected := map[string]string{
		"Entry.sysml": "03cdbbef1b87161c4114a7ee2c4b0fa70882db0106e4bb418e6b3b9338f2275f",
		"Decoy.sysml": "f1cf336cc9e3f0746b821d976f522bc1357b4ed0c4a4e103c9203d8986f20d38",
		"Logic.sysml": "f282161ec0765e4e9ddc17199d9db782c1f269497f599cdebc782d6ec69f5b29",
	}
	got, err := manifest(fixtures)
	if err != nil || !maps.Equal(expected, got) {
		return fmt.Errorf("fixture differs from the reviewed R2 closure")
	}
	selected, err := fingerprint(fixtures)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(profile)
	if err != nil {
		return err
	}
	id, err := admission(raw, selected)
	if err != nil {
		return err
	}
	checks := map[string]evidence{}
	controls := []struct {
		label, name string
		want        int
	}{{"selected", scenario, 3}, {"decoy", "UC01ProbeDecoy::Quick", 8}, {"prior", scenario, 2}}
	for _, c := range controls {
		result, err := entry(c.label, c.name, dest)
		if err != nil {
			return fmt.Errorf("%s: %w", c.label, err)
		}
		checks[c.label] = result
	}
	for _, c := range controls {
		result := checks[c.label]
		matches := maps.Equal(result.Files, expected) && result.Fingerprint == selected && result.Scenario == scenario && result.Graph == graphSHA
		if matches != (c.label == "selected") {
			return fmt.Errorf("incorrect attribution: %s", c.label)
		}
		if result.Result != c.want {
			return fmt.Errorf("wrong result for %s: %d", c.label, result.Result)
		}

	}
	binary, err = os.ReadFile(tool)
	if err != nil || digest(binary) != toolSHA {
		return fmt.Errorf("changed simulator")
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(map[string]any{"invocation": id, "ingress": digest(raw), "tool": toolSHA, "independent_readiness_controls": checks})
}

func entry(label, name, dest string) (result evidence, err error) {
	root, err := os.MkdirTemp("", "early-entry-")
	if err != nil {
		return result, err
	}
	defer os.RemoveAll(root)
	if err = os.CopyFS(root, os.DirFS(fixtures)); err != nil {
		return result, err
	}
	if label == "prior" {
		file := filepath.Join(root, "Entry.sysml")
		data, err := os.ReadFile(file)
		if err != nil {
			return result, err
		}
		if err = os.WriteFile(file, bytes.ReplaceAll(data, []byte("cycles = 3"), []byte("cycles = 2")), 0600); err != nil {
			return result, err
		}
	}
	before, err := manifest(root)
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, "-no-record-cache", "-graphs", name, "Decoy.sysml", "Entry.sysml", "Logic.sysml")
	cmd.Dir = root
	cmd.Stderr = os.Stderr
	graph, err := cmd.Output()
	if err != nil {
		return result, err
	}
	if !matchesGraph(graph, name) {
		return result, fmt.Errorf("wrong graph")
	}
	result.Graph = digest(graph)
	result.Scenario = name
	trace, pid, err := simulate(root, name)
	if writeErr := os.WriteFile(filepath.Join(dest, label+".trace"), trace, 0600); writeErr != nil {
		return result, writeErr
	}
	if err != nil {
		return result, err
	}
	result.PID = pid
	result.Trace = digest(trace)
	begin, finish, completed := bytes.Index(trace, []byte("token 1@beginFixture")), bytes.Index(trace, []byte("token 1@finishFixture")), bytes.Index(trace, []byte("Final state: Completed"))
	if bytes.Count(trace, []byte("token 1@beginFixture")) != 1 {
		return result, fmt.Errorf("missing or duplicate entry")
	}
	if begin >= finish || finish >= completed {
		return result, fmt.Errorf("wrong entry order")
	}
	matches := regexp.MustCompile(`(?m)^    observed = (\d+)$`).FindAllSubmatch(trace, -1)
	if len(matches) != 1 {
		return result, fmt.Errorf("missing unique result")
	}
	result.Result, err = strconv.Atoi(string(matches[0][1]))
	if err != nil {
		return result, err
	}
	result.Files, err = manifest(root)
	if err != nil || !maps.Equal(before, result.Files) {
		return result, fmt.Errorf("changed worker closure")
	}
	result.Fingerprint, err = fingerprint(root)
	return result, err
}

func matchesGraph(graph []byte, name string) bool {
	var data map[string]any
	if !utf8.Valid(graph) || json.Unmarshal(graph, &data) != nil || data["subject"] != name {
		return false
	}
	actions, _ := data["actions"].([]any)
	if len(actions) == 0 {
		return false
	}
	first, _ := actions[0].(map[string]any)
	return first["scope"] == name
}

func admission(raw []byte, selected string) (string, error) {
	lines := bytes.ReplaceAll(raw, []byte("\r"), []byte("\n"))
	ids := regexp.MustCompile(`admitted operation=simulate-early .*AttemptId:([a-f0-9]+) .*Fingerprint:`+selected+"} ScenarioId:"+scenario+"}").FindAllSubmatch(lines, -1)
	if !utf8.Valid(raw) || len(ids) != 1 {
		return "", fmt.Errorf("unmatched protected invocation")
	}
	return string(ids[0][1]), nil
}
