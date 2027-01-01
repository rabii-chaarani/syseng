package workspace_test

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/workspace"
)

func TestSysMLImport(t *testing.T) {
	if os.Getenv("SYSENG_TEST_OPEN_SYSML") != "1" {
		t.Skip("requires the pinned native OpenSysML worker")
	}
	if _, err := exec.LookPath("sysml"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	t.Setenv("SYSENG_ENABLE_WINDOWS_WORKER", "1")
	h, launch, err := workspace.Open(origin, fstest.MapFS{}, workspace.Project{ReadSettings: func(context.Context) (api.ApprovalSettings, error) {
		return api.ApprovalSettings{PolicyRevision: "test"}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(launch)
	var auth struct{ Session string }
	if err = json.Unmarshal(post(h, "pair", origin, u.Fragment, "{}").Body.Bytes(), &auth); err != nil {
		t.Fatal(err)
	}
	const body = `{"files":[{"path":"model/system.sysml","contents":"package Example { private import Devices::*; part controller : Panel; part backup : Panel; requirement active { subject device : Panel; } assert satisfy active by controller; assert not satisfy active by backup; }"},{"path":"model/parts/panel.sysml","contents":"package Devices { part def Panel { port power; } }"}]}`
	if post(h, "importModel", origin, "", body).Code != 403 {
		t.Fatal("unpaired conversion")
	}
	if post(h, "importModel", origin, auth.Session, strings.Repeat(" ", 8<<20)+body).Code != 413 {
		t.Fatal("oversized request")
	}
	r := post(h, "importModel", origin, auth.Session, body)
	if r.Code != 200 {
		t.Fatalf("import status %d: %.240s", r.Code, r.Body.String())
	}
	var rows []struct {
		Kind    string `json:"@type"`
		Negated bool   `json:"isNegated"`
		Subject struct {
			ID string `json:"@id"`
		} `json:"subject"`
		Name string          `json:"qualifiedName"`
		Type json.RawMessage `json:"type"`
		ID   string          `json:"@id"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	var panel, link string
	claims := map[string]bool{}
	for _, row := range rows {
		if row.Kind == "SatisfyRequirementUsage" {
			claims[row.Subject.ID] = row.Negated
		}
		if row.Name == "Devices::Panel" {
			panel = row.ID
		}
		if row.Name == "Example::controller" {
			var refs []struct {
				ID string `json:"@id"`
			}
			if err := json.Unmarshal(row.Type, &refs); err != nil || len(refs) != 1 {
				t.Fatal("missing part type", err)
			}
			link = refs[0].ID
		}
	}
	if negated, found := claims["Example__controller"]; !found || negated || !claims["Example__backup"] {
		t.Fatalf("lost satisfaction polarity: %v", claims)
	}
	if panel == "" || link != panel {
		t.Fatal("lost cross-file type reference")
	}
	for _, broken := range []string{`{"files":[]}`, `{"files":[{"path":"../escape.sysml","contents":"package Outside;"}]}`, `{"files":[{"path":"a.sysml","contents":"package Bad {"}]}`, `{"files":[{"path":"bad.txt","contents":"package B;"}]}`, `{"files":[{"path":"a.sysml","contents":"package A;"},{"path":"a.sysml","contents":"package B;"}]}`} {
		if post(h, "importModel", origin, auth.Session, broken).Code == 200 {
			t.Fatal("accepted invalid sources")
		}
	}
}

func TestFullSysengImport(t *testing.T) {
	if os.Getenv("SYSENG_TEST_FULL_IMPORT") != "1" {
		t.Skip("full repository import")
	}
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	t.Setenv("SYSENG_ENABLE_WINDOWS_WORKER", "1")
	h, link, err := workspace.Open(origin, fstest.MapFS{}, workspace.Project{ReadSettings: func(context.Context) (api.ApprovalSettings, error) {
		return api.ApprovalSettings{PolicyRevision: "test"}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(link)
	var auth struct{ Session string }
	if err = json.Unmarshal(post(h, "pair", origin, u.Fragment, "{}").Body.Bytes(), &auth); err != nil {
		t.Fatal(err)
	}
	var files []map[string]string
	root := os.DirFS("../..")
	err = fs.WalkDir(root, "model", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".sysml") {
			return nil
		}
		text, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		files = append(files, map[string]string{"path": path, "contents": string(text)})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(map[string]any{"files": files})
	if err != nil {
		t.Fatal(err)
	}
	r := post(h, "importModel", origin, auth.Session, string(data))
	if r.Code != 200 {
		t.Fatalf("import status %d: %.240s", r.Code, r.Body.String())
	}
	t.Logf("%d sources, %d bytes of viewer JSON", len(files), r.Body.Len())
	var nodes []struct {
		Name string `json:"qualifiedName"`
	}
	if err = json.Unmarshal(r.Body.Bytes(), &nodes); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"SysengSystem::Syseng", "SysengSystem::Syseng::workspace", "SysengSystem::Syseng::broker", "SysengUC01Workflow::DesignNewSystemWorkflow"} {
		if !slices.ContainsFunc(nodes, func(n struct {
			Name string `json:"qualifiedName"`
		}) bool {
			return n.Name == name
		}) {
			t.Error("missing", name)
		}
	}
}

func TestConcurrentImports(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	waiting, release := make(chan struct{}, 2), make(chan struct{})
	h, link, err := workspace.Open(origin, fstest.MapFS{}, workspace.Project{ReadSettings: func(ctx context.Context) (api.ApprovalSettings, error) {
		select {
		case waiting <- struct{}{}:
		default:
		}
		select {
		case <-release:
		case <-ctx.Done():
		}
		return api.ApprovalSettings{}, context.Canceled
	}})
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(link)
	var auth struct{ Session string }
	if err = json.Unmarshal(post(h, "pair", origin, u.Fragment, "{}").Body.Bytes(), &auth); err != nil {
		t.Fatal(err)
	}
	submit := func() int {
		return post(h, "importModel", origin, auth.Session, `{"files":[{"path":"m.sysml","contents":"package P;"}]}`).Code
	}
	done := make(chan int, 2)
	go func() { done <- submit() }()
	select {
	case <-waiting:
	case <-time.After(time.Second):
		t.Fatal("import did not start")
	}
	go func() { done <- submit() }()
	select {
	case code := <-done:
		if code != 409 {
			t.Error("second import", code)
		}
	case <-time.After(time.Second):
		t.Error("no busy response")
	}
	close(release)
	if code := <-done; code != 403 {
		t.Error("retired access", code)
	}
}
