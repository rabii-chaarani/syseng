package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const publishedModel = "7a1e04544841ce7396ad565764ac488ce709daf28ef9d9e3537d6a4d2403b7fd"

func TestPR1Identity(t *testing.T) {
	d := &disposition{ApprovedModelSha256: pr1Model}
	if !matches(pr1Model, d, pr1Model) || matches(publishedModel, d, pr1Model) || matches(pr1Model, &disposition{ApprovedModelSha256: publishedModel}, pr1Model) {
		t.Fatal("incorrect PR1 evidence eligibility")
	}
}
func TestChangedDisposition(t *testing.T) {
	const file = "docs/pr1-action-binding-dispositions.json"
	var data node
	if err := json.Unmarshal(read(t, rootPath(t), file), &data); err != nil {
		t.Fatal(err)
	}
	counts := child(data, "expectedEvidence")
	counts["bindingRows"] = counts["bindingRows"].(float64) + 1
	if data["approvedModelSha256"] != pr1Model {
		t.Fatal("fixture drift")
	}
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	write(t, root, file, append(b, '\n'))
	var got disposition
	if err := json.Unmarshal(read(t, root, file), &got); err != nil || got.ApprovedModelSha256 != pr1Model {
		t.Fatal(err)
	}
	if _, err := loadDisposition(filepath.Join(root, file), dispositionHash); err == nil || !strings.Contains(err.Error(), "reviewed disposition bytes") {
		t.Fatal(err)
	}
}

func TestSameSnapshot(t *testing.T) {
	root := t.TempDir()
	path := "model/system_model.sysml"
	original := []byte("package SysengSnapshotSample { part def Syseng { } }\n")
	write(t, root, path, original)
	write(t, root, "src/.gitkeep", nil)
	rev, _, err := snapshot(root, "", []string{path})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(node{"approvedModelSha256": rev})
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, "docs/pr1-action-binding-dispositions.json", data)
	element := node{"@id": "snapshot-action", "@type": "ActionDefinition", "declaredName": "SnapshotAction", "qualifiedName": "SysengSnapshotSample::SnapshotAction", "sysx:sourceLine": 1}
	var exported string
	calls := 0
	c := commands{modelPin: rev, docPin: hash(data),
		export: func(_ context.Context, s settings) ([]node, error) {
			if len(s.paths) != 1 {
				t.Fatal(s.paths)
			}
			exported = s.paths[0]
			write(t, root, path, []byte("package ChangedAfterSnapshot { }\n"))
			return []node{element}, nil
		},
		legacy: func(_ context.Context, s settings, pr1 bool) ([]node, error) {
			changed, _, err := snapshot(s.root, "", []string{path})
			if !pr1 || s.revision != rev || err != nil || s.revision == changed {
				t.Fatal(s, err)
			}
			calls++
			return []node{}, nil
		},
		check: func(a audit) (int, error) {
			if len(a.Concrete) != 0 || !reflect.DeepEqual(a.Graph, []node{element}) || a.Revision != rev || len(a.Files) != 1 || a.Files[0] != exported || a.ModelRoot != filepath.Dir(filepath.Dir(exported)) || !bytes.Equal(read(t, a.ModelRoot, path), original) {
				t.Fatal(a)
			}
			calls++
			return 0, nil
		}}
	if status, err := c.run(t.Context(), settings{root: root}, true, false, io.Discard); status != 0 || err != nil || calls != 2 {
		t.Fatal(status, err, calls)
	}
}

func TestCompilerRejectsDifferentSnapshotFirst(t *testing.T) {
	root := t.TempDir()
	tool := []byte("#!/bin/sh\n")
	for _, file := range []string{"sysml", "go"} {
		write(t, root, file, tool)
	}
	v := "go version go1.27.4 darwin/arm64"
	model := strings.Repeat("a", 64)
	b, err := json.Marshal(node{"version": 1, "model": model, "openSysML": hash(tool), "go": v, "files": node{}, "observationBindings": []any{}, "actionBindings": []any{}})
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, manifestFile, b)
	cmd := exec.CommandContext(t.Context(), "python3", "-B", "-c", `from pathlib import Path
from unittest.mock import Mock
import sys,json
import go_compiler_binding_check as v
root=Path(sys.argv[1])
v._run=Mock(side_effect=["sysml v0.13.0",sys.argv[2]])
v.snapshot_model=Mock(return_value=(sys.argv[3],[]))
v._reviewed_runtime=Mock()
v.export_model=Mock()
try:
    v.audit_go_bindings(root,str(root/"sysml"),str(root/"go"),pr1_baseline=True,required_model_sha256=sys.argv[4])
except ValueError as e:
    print(json.dumps([str(e),v._reviewed_runtime.called,v.export_model.called]))`, root, v, model, strings.Repeat("b", 64))
	cmd.Dir = "../../../planning"
	out, err := cmd.CombinedOutput()
	var result []any
	if err != nil || json.Unmarshal(out, &result) != nil || len(result) != 3 || !strings.Contains(result[0].(string), "CLI-verified model") || result[1] != false || result[2] != false {
		t.Fatalf("%v %s", err, out)
	}
}

func TestRuntimeReviewExclusiveToCurrent(t *testing.T) {
	root := rootPath(t)
	var fingerprint string
	observeRuntime := func(dir string) string {
		cmd := exec.CommandContext(t.Context(), "python3", "-B", "-c", `import sys
from pathlib import Path
from go_compiler_binding_check import runtime_inputs
print(runtime_inputs(Path(sys.argv[1]))[0])`, dir)
		cmd.Dir = "../../../planning"
		data, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatal(err, string(data))
		}
		return strings.TrimSpace(string(data))
	}
	fingerprint = observeRuntime(root)
	names, err := modelFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	rev, _, err := snapshot(root, "", names)
	if err != nil {
		t.Fatal(err)
	}
	if runtimePair(rev, fingerprint) != nil || runtimePair(publishedModel, fingerprint) == nil {
		t.Fatal(rev, fingerprint)
	}
	cmd := exec.CommandContext(t.Context(), "python3", "-B", "-c", `import sys
from pathlib import Path
from go_compiler_binding_check import _reviewed_runtime
try:
    _reviewed_runtime(Path(sys.argv[1]),sys.argv[2])
except ValueError as e:
    print(str(e))`, root, rev)
	cmd.Dir = "../../../planning"
	b, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(b), "reviewed Go runtime fingerprint") {
		t.Fatalf("%v %s", err, b)
	}
	temp := t.TempDir()
	for _, file := range []string{"go.mod", "go.sum"} {
		write(t, temp, file, read(t, root, file))
	}
	for _, dir := range []string{"src/Syseng/modelruntime", "src/Syseng/modelvalue"} {
		if err := os.CopyFS(filepath.Join(temp, dir), os.DirFS(filepath.Join(root, dir))); err != nil {
			t.Fatal(err)
		}
	}
	if observeRuntime(temp) != fingerprint {
		t.Fatal("runtime fixture does not match")
	}
	for _, file := range []string{"go.mod", "go.sum", "src/Syseng/modelruntime/run.go", "src/Syseng/modelvalue/values.go"} {
		original := read(t, temp, file)
		write(t, temp, file, append(original, '\n'))
		if err := runtimePair(rev, observeRuntime(temp)); err == nil || !strings.Contains(err.Error(), "runtime pair") {
			t.Error(file, err)
		}
		write(t, temp, file, original)
	}
}
