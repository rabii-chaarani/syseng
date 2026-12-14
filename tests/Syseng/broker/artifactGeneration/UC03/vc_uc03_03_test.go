//go:build darwin && arm64

// VC-UC03-03 is a documented native observation procedure, not a generated
// model replay. The controlled peer supplies the owner's typed model input.
package verification_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
	"time"

	ag "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestVCUC0303(t *testing.T) {
	for _, mode := range []ag.StructureUse{ag.StructureUseSetup, ag.StructureUseComparison} {
		for _, outcome := range []string{"structureReturned", "failureReported"} {
			t.Run(string(mode)+"/"+outcome, func(t *testing.T) {
				input := uc03Model(uc03Category(outcome == "structureReturned", "folder:service"))
				raw, err := json.Marshal(input)
				requireCapture(t, err)
				model := newObservedRoot(t, "model.json", raw)
				repo := newObservedRoot(t, "inventory", []byte("folder:conflicting-repository"))
				t.Chdir(repo.dir)
				modelWatch, repoWatch := watchRoot(t, model), watchRoot(t, repo)
				staged := observeUC03Call(t, model, repo, mode)
				model.check(t)
				repo.check(t)
				modelWatch.requireQuiet(t)
				repoWatch.requireQuiet(t)
				if len(staged.Effects) != 0 {
					t.Fatal("unexpected effects", staged.Effects)
				}
				if got, want := uc03Reply(t, staged), expectedUC03(mode, outcome); !reflect.DeepEqual(got, want) {
					t.Fatalf("reply %+v, want %+v", got, want)
				}
				t.Logf("capture=complete mode=%s terminal=%s model=%x repository=%x effects=0 modelWrites=0 repositoryWrites=0", mode, outcome, model.digest, repo.digest)
			})
		}
	}
}

func expectedUC03(mode ag.StructureUse, outcome string) api.ComponentStructureReply {
	if outcome == "failureReported" {
		return api.ComponentStructureReply{Failure: &ag.GenerationFailure{Reason: "unresolved categories", UnresolvedCategories: []string{"folders"}}}
	}
	return api.ComponentStructureReply{Structure: &ag.ComponentStructure{
		IntendedUse: mode, Folders: []string{"folder:service"}, Modules: []string{"module:service"},
		InternalParts: []string{"part:store"}, Interfaces: []string{"port:query"}, Dependencies: []string{"type:record"},
	}}
}

func observeUC03Call(t *testing.T, model, repo observedRoot, mode ag.StructureUse) *ports.StagedWorkflowResult {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	dispatch, bound, _ := uc03Dispatch(t.Name(), mode)
	bound.ModelEntry = model.file
	bound.Scope.SnapshotId = fmt.Sprintf("%x", model.digest)
	dispatch.ModelEvidenceSelection = &bound
	dispatch.RepositoryEvidenceScope = &ports.EvidenceScope{ProjectId: bound.Scope.ProjectId, SnapshotId: fmt.Sprintf("%x", repo.digest)}
	exchange := ports.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "read-" + t.Name()}
	lanes := newUC03OwnerPorts()
	lanes.dispatch <- dispatch
	done := startUC03Owner(ctx, lanes, exchange)
	request := receiveUC03Owner(t, lanes.modelRequests)
	assertUC03ModelRequest(t, request, bound, exchange)
	raw, err := os.ReadFile(request.ModelEntry)
	requireCapture(t, err)
	if sha256.Sum256(raw) != model.digest {
		t.Fatal("model changed before inspection")
	}
	var submitted ports.SubmittedModel
	requireCapture(t, json.Unmarshal(raw, &submitted))
	lanes.modelEvidence <- uc03Evidence(request.Scope, *request.Exchange, submitted)
	result := finishUC03Owner(t, done, lanes.staged)
	if len(lanes.staged)+len(lanes.modelRequests)+len(lanes.modelEvidence) != 0 {
		t.Fatal("unmatched owner exchange")
	}
	return result
}

type observedRoot struct {
	dir, file          string
	rootInfo, fileInfo os.FileInfo
	digest             [32]byte
}

func newObservedRoot(t *testing.T, name string, data []byte) observedRoot {
	dir := t.TempDir()
	file := filepath.Join(dir, name)
	requireCapture(t, os.WriteFile(file, data, 0600))
	rootInfo, err := os.Lstat(dir)
	requireCapture(t, err)
	fileInfo, err := os.Lstat(file)
	requireCapture(t, err)
	return observedRoot{dir, file, rootInfo, fileInfo, sha256.Sum256(data)}
}

func (r observedRoot) check(t *testing.T) {
	t.Helper()
	entries, err := os.ReadDir(r.dir)
	requireCapture(t, err)
	if len(entries) != 1 || entries[0].Name() != filepath.Base(r.file) {
		t.Fatal("changed fixture inventory", r.dir)
	}
	for path, prior := range map[string]os.FileInfo{r.dir: r.rootInfo, r.file: r.fileInfo} {
		now, err := os.Lstat(path)
		requireCapture(t, err)
		if !os.SameFile(now, prior) {
			t.Fatal("replaced fixture", path)
		}
	}
	data, err := os.ReadFile(r.file)
	requireCapture(t, err)
	if sha256.Sum256(data) != r.digest {
		t.Fatal("fixture bytes changed", r.file)
	}
}

func requireCapture(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("capture incomplete: %v", err)
	}
}

type rootWatch struct {
	queue int
	paths map[uint64]string
}

const mutations = syscall.NOTE_WRITE | syscall.NOTE_DELETE | syscall.NOTE_RENAME | syscall.NOTE_LINK | syscall.NOTE_EXTEND | syscall.NOTE_ATTRIB

func watchRoot(t *testing.T, r observedRoot) rootWatch {
	q, err := syscall.Kqueue()
	requireCapture(t, err)
	t.Cleanup(func() { requireCapture(t, syscall.Close(q)) })
	w := rootWatch{q, map[uint64]string{}}
	for _, path := range []string{r.dir, r.file} {
		fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		requireCapture(t, err)
		t.Cleanup(func() { requireCapture(t, syscall.Close(fd)) })
		var change syscall.Kevent_t
		syscall.SetKevent(&change, fd, syscall.EVFILT_VNODE, syscall.EV_ADD|syscall.EV_CLEAR|syscall.EV_RECEIPT)
		change.Fflags = mutations | syscall.NOTE_REVOKE
		receipt := make([]syscall.Kevent_t, 1)
		n, err := syscall.Kevent(q, []syscall.Kevent_t{change}, receipt, &syscall.Timespec{})
		requireCapture(t, err)
		if n != 1 || receipt[0].Ident != change.Ident || receipt[0].Flags&syscall.EV_ERROR == 0 || receipt[0].Data != 0 {
			t.Fatalf("capture incomplete: register %s: %+v", path, receipt)
		}
		w.paths[change.Ident] = path
	}
	w.requireQuiet(t)
	return w
}

func (w rootWatch) drain(t *testing.T) map[string]uint32 {
	seen := map[string]uint32{}
	events := make([]syscall.Kevent_t, len(w.paths))
	for {
		n, err := syscall.Kevent(w.queue, nil, events, &syscall.Timespec{})
		requireCapture(t, err)
		if n == 0 {
			return seen
		}
		for _, event := range events[:n] {
			path, ok := w.paths[event.Ident]
			if !ok || event.Filter != syscall.EVFILT_VNODE || event.Flags&syscall.EV_ERROR != 0 || event.Fflags & ^uint32(mutations) != 0 || event.Fflags == 0 {
				t.Fatalf("capture incomplete: unexpected event %+v", event)
			}
			seen[path] |= event.Fflags
		}
	}
}

func (w rootWatch) requireQuiet(t *testing.T) {
	t.Helper()
	if events := w.drain(t); len(events) != 0 {
		t.Fatalf("unexpected workspace mutations: %#v", events)
	}
}

// Separate control intervals prevent one coalesced event from satisfying
// several controls. Every operation restores the original content.
func TestVCUC0303WriteControls(t *testing.T) {
	for _, file := range []string{"model.json", "inventory"} {
		for _, kind := range []string{"create", "modify", "rename", "delete"} {
			t.Run(file+"/"+kind, func(t *testing.T) {
				original := []byte("original")
				r := newObservedRoot(t, file, original)
				w := watchRoot(t, r)
				path, mask := mutateAndRestore(t, r, kind, original)
				data, err := os.ReadFile(r.file)
				requireCapture(t, err)
				if !bytes.Equal(data, original) {
					t.Fatal("mutation was not restored")
				}
				seen := w.drain(t)
				if seen[path]&mask == 0 {
					t.Fatalf("missed %s on %s: %#v", kind, path, seen)
				}
				t.Logf("detected %s on %s despite restored content: %#v", kind, file, seen)
			})
		}
	}
}

func mutateAndRestore(t *testing.T, r observedRoot, kind string, original []byte) (string, uint32) {
	temp := filepath.Join(r.dir, "temporary")
	switch kind {
	case "create":
		requireCapture(t, os.WriteFile(temp, original, 0600))
		requireCapture(t, os.Remove(temp))
		return r.dir, syscall.NOTE_WRITE
	case "modify":
		requireCapture(t, os.WriteFile(r.file, []byte("modified"), 0600))
		requireCapture(t, os.WriteFile(r.file, original, 0600))
		return r.file, syscall.NOTE_WRITE
	case "rename":
		requireCapture(t, os.Rename(r.file, temp))
		requireCapture(t, os.Rename(temp, r.file))
		return r.file, syscall.NOTE_RENAME
	case "delete":
		requireCapture(t, os.Remove(r.file))
		requireCapture(t, os.WriteFile(r.file, original, 0600))
		return r.file, syscall.NOTE_DELETE
	}
	t.Fatal("unrecognized mutation")
	return "", 0
}
