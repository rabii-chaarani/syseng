//go:build workspace

package projectRecords_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	syseng "github.com/rabii-chaarani/syseng/src/Syseng"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	adapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestLiveWorkspaceRevision(t *testing.T) {
	if os.Getenv("SYSENG_TEST_OPEN_SYSML") != "1" {
		t.Skip("requires pinned OpenSysML")
	}
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	t.Setenv("SYSENG_ENABLE_WINDOWS_WORKER", "1")
	store, a, _, _ := openStandaloneFixture(t, filepath.Join(t.TempDir(), "project.sqlite"))
	scratch := t.TempDir()
	owner := dc.Standalone{Project: a.Caller.ProjectId}
	owner.Read = func(_ context.Context, id string) (rows []records.StandaloneRevision, err error) {
		withStandaloneFence(t, store, a, func(ctx context.Context) error { rows, err = store.LoadStandalone(ctx, a, id); return err })
		return
	}
	owner.Save = func(_ context.Context, id string, n api.UC01CapturedNeeds, prev string, r records.StandaloneRevision) error {
		withStandaloneFence(t, store, a, func(ctx context.Context) error { return store.SaveStandalone(ctx, a, id, n, prev, r) })
		return nil
	}
	owner.Validate = func(ctx context.Context, files []bc.SourceFile) ([]string, error) {
		return adapter.ValidateStandaloneDesign(ctx, "sysml", scratch, files)
	}
	reviews := 0
	owner.Review = func(context.Context, string, string, string, string, []bc.SourceFile) (string, error) {
		reviews++
		return "", nil
	}
	var call api.DesignCall
	err := json.Unmarshal([]byte(`{"problemInput":{"text":"Signal completion"},"needsInput":{"problemContext":"kitchen","affectedStakeholders":["cook"],"desiredOutcomes":["hear an alert"],"rationale":["avoid overcooking"]},"draft":{"stageName":"Needs","baseRevision":"new","files":[{"path":"Needs.sysml","contents":"package Kitchen { part def Timer { port alarm; } }"}]}}`), &call)
	if err != nil {
		t.Fatal(err)
	}
	reply, err := owner.Submit(t.Context(), call)
	if err != nil || reply.Standalone == nil || reply.Standalone.Status != "pending" {
		t.Fatalf("draft failed: %+v %v", reply.Standalone, err)
	}
	id := reply.Standalone.DesignId
	engineer := api.AuthenticatedCaller{ProjectId: a.Caller.ProjectId, PrincipalId: "reviewer", Role: api.CallerRoleEngineer}
	reader := &dc.WorkspaceReader{Records: store, Author: a.Caller, Profile: a.ProfileId, DesignID: id, Resolve: (adapter.Adapter{SysML: "sysml"}).ViewSources}
	access := dc.WorkspaceReviews{Records: store, Design: reader, Enrolled: func(_ context.Context, c api.AuthenticatedCaller) bool { return c == engineer }}
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	ready := make(chan string)
	done := make(chan error, 1)
	go func() {
		done <- syseng.ServeWorkspace(ctx, new(gateway.OperationGateway), access, engineer, nil, ready)
	}()
	var link *url.URL
	select {
	case raw := <-ready:
		link, err = url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
	case err := <-done:
		t.Fatal("launch", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	send := func(action, token, body string, out any) {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, "POST", link.JoinPath("api", action).String(), strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", "http://"+link.Host)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(out) != nil {
			t.Fatal(action, res.StatusCode)
		}
	}
	var auth struct{ Session string }
	send("pair", link.Fragment, "{}", &auth)
	var got api.WorkspaceStatus
	send("readWorkspace", auth.Session, `{"designId":"`+id+`"}`, &got)
	if got.Revision == nil || got.Revision.RevisionKey != reply.Standalone.Revision || got.ModelApiJson == nil || !strings.Contains(*got.ModelApiJson, "Kitchen::Timer::alarm") || reviews != 1 {
		t.Fatal("missing exact projection or extra review", got.Findings, reviews)
	}
}
